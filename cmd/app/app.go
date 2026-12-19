package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/erashaperavm/BartmossRoar/core/api/configs"
	"github.com/erashaperavm/BartmossRoar/core/crypto"
	"github.com/erashaperavm/BartmossRoar/core/crypto/factory"
	"github.com/erashaperavm/BartmossRoar/core/crypto/key_manage"
	"github.com/erashaperavm/BartmossRoar/core/database"
	"github.com/erashaperavm/BartmossRoar/core/message"
	"github.com/erashaperavm/BartmossRoar/core/transport"
	"github.com/erashaperavm/BartmossRoar/core/utils"
	"github.com/spf13/cobra"
)

type App struct {
	cfg       Config
	db        database.DB
	dedupDB   database.DedupDB
	messageDB database.MessagesDB
	msgIDsDB  database.MsgIDsDB
	nodesDB   database.NodeDB
	potDB     database.PoTDB
	wd        string
	apiConfig configs.ApiConfig
	ts        []transport.Transport
	hasher    crypto.Hasher
	bls       struct {
		crypto.BlsScheme
		crypto.BlsSigner
		crypto.BlsPublicKey
	}
	kdf crypto.KeyDeriver
	kem struct {
		crypto.KEMPublicKey
		crypto.KEMPrivateKey
	}
	signer    crypto.Signer
	symCipher crypto.SymmetricCipher
}

func NewApp() *App {
	wd, err := os.Getwd()
	if err != nil {
		panic("can not get workdir")
	}

	// Load api config, br config
	brPath := path.Join(wd, "br.json")
	brCfg, err := ReadBrConfig(brPath)
	if err != nil {
		panic(err)
	}

	apiPath := path.Join(wd, "api_config.yaml")
	apiCfg, err := configs.ReadApiConfig(apiPath)
	if err != nil {
		panic(err)
	}

	var ts []transport.Transport
	for _, proto := range brCfg.Protocols {
		switch proto {
		case transport.ProtoToString(transport.TCP):
			for _, addr := range brCfg.AddressesIfTCP {
				t, err := transport.NewTCP(addr)
				if err != nil {
					panic(err)
				}
				ts = append(ts, t)
			}
		case transport.ProtoToString(transport.Tor):
			for _, port := range brCfg.LocalPortsIfTor {
				t, err := transport.NewTor(port, false) // do not use existing tor hidden service for now
				if err != nil {
					panic(err)
				}
				ts = append(ts, t)
			}
		default:
			panic("unsupported network protocol")
		}
	}

	return &App{
		wd:        wd,
		cfg:       brCfg,
		apiConfig: apiCfg,
		ts:        ts,
		// todo
	}
}

func (a *App) Start() error {
	// check there is badger db folder
	ok, err := utils.IsBadgerDir(a.wd)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%s has no valid badger db. ", a.wd)
	}

	rootCmd := &cobra.Command{
		Use:   "br",
		Short: "BartmossRoar Core CLI tool. ",
		Long:  "Hidden your identity, chat free. ",
	}

	rootCmd.AddCommand(a.joinCmd())
	rootCmd.AddCommand(a.startCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}

	return nil
}

func (a *App) joinCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "join",
		Short:   "join a group",
		Long:    "join a bartmoss roar group",
		Example: "br join network.json",
		RunE: func(cmd *cobra.Command, args []string) error {
			// read the JSON
			networkJson := args[0]
			networkJsonBytes, err := os.ReadFile(networkJson)
			if err != nil {
				return err
			}

			// check if joined
			wd, err := os.Getwd()
			if err != nil {
				panic("can not get workdir")
			}
			networkID := strings.Trim(networkJson, ".json")
			pathToNtwk := path.Join(wd, "networks", networkID)
			if err := os.MkdirAll(filepath.Dir(pathToNtwk), 0750); err != nil {
				return fmt.Errorf("create parent dir: %w", err)
			}
			err = os.Mkdir(pathToNtwk, 0750)
			switch {
			case err == nil:
				// create dir successfully
			case errors.Is(err, fs.ErrExist):
				return errors.New("the network is joined")
			default:
				return fmt.Errorf("create network dir: %w", err)
			}

			// unmarshal
			nodeSetInfo, err := UnmarshalJSONToNodeSetInfo(networkJsonBytes)
			if err != nil {
				return err
			}

			// create connection with given nodes sequentially, if nobody response
			// it indicates a broken network or out-date network
			count := 0
			for _, node := range nodeSetInfo.Nodes {
				for _, nodeAddr := range node.Address {
					switch transport.WhichProtocol(nodeAddr) {
					case transport.TCP:
						for _, t := range a.ts {
							if t.Protocol() != transport.TCP {
								continue
							}
							// get a tcp transport instance
							err := t.Send(transport.NodeAddr{
								Protocol: transport.TCP,
								Address:  strings.Trim(nodeAddr, "tcp://"),
							}, message.OnlyTryPleaseIgnore)
							if err != nil {
								return err
							}
							// success
							count += 1
							break
						}
					case transport.Tor:
						for _, t := range a.ts {
							if t.Protocol() != transport.Tor {
								continue
							}
							// get a tor transport instance
							err := t.Send(transport.NodeAddr{
								Protocol: transport.Tor,
								Address:  nodeAddr,
							}, message.OnlyTryPleaseIgnore)
							if err != nil {
								return err
							}
							// success
							count += 1
							break
						}
					default:
						return errors.New("unsupported network protocol")
					}
				}
			}

			ratio := count / len(nodeSetInfo.Nodes)
			println("network %v success ratio: %v", networkJson, ratio)

			if count <= 2 {
				return errors.New("too few nodes")
			}

			// 有较多存活节点，载入数据库
			// 暂时无响应的也存入，因为可能是临时掉线
			// 可以后期使用 GC 清理
			db, dedup, messages, msgids, nodes, pot, err := database.Open(database.Options{
				Path: pathToNtwk,
			})
			if err != nil || db == nil {
				return nil
			}
			defer db.Close()

			a.dedupDB = dedup
			a.messageDB = messages
			a.msgIDsDB = msgids
			a.nodesDB = nodes
			a.potDB = pot

			for _, node := range nodeSetInfo.Nodes {
				err := a.nodesDB.RecordNode(database.NodeRecord{
					Identity:   database.ID(node.Identity),
					SignKey:    node.SignKey,
					EncryptKey: node.EncryptKey,
					Address:    node.Address,
				})
				if err != nil {
					return err
				}
			}

			// create key pair (bls + sign)
			blsSigner, blsPk, err := factory.NewBLSSigner(crypto.Bls12381)
			if err != nil {
				return err
			}
			if blsSigner == nil || blsPk == nil {
				return errors.New("failed to create bls signer")
			}
			bsb, err := blsPk.MarshalBinary()
			if err != nil {
				return err
			}

			signer87, pk87, err := factory.NewSigner(crypto.SignMLDSA87)
			if err != nil {
				return err
			}
			if signer87 == nil || pk87 == nil {
				return errors.New("failed to create signer87")
			}
			s87b, err := signer87.Bytes()
			if err != nil {
				return err
			}

			hasher, err := factory.NewHasher(crypto.HashSHA256)
			if err != nil {
				return err
			}
			if hasher == nil {
				return errors.New("failed to create hasher")
			}

			identity := hasher.Hash(s87b)

			// store the keys into auths/secret.json
			nodeSecret := NodeSecret{
				Identity:    identity[:],
				RootSignKey: s87b,
				BlsKey:      bsb,
			}

			secretJson, err := MarshalNodeSecretToJSON(nodeSecret)
			if err != nil {
				return err
			}

			secretJsonPath := filepath.Join(a.wd, "auths", "secret.json")
			err = os.WriteFile(secretJsonPath, secretJson, 0666)
			if err != nil {
				return err
			}

			return nil
		},
	}
}

func (a *App) startCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "start the node",
		Long: `Start the BartmossRoar node.
			The node will:
				1. Discover neighbor nodes in the channel
				2. Sync and rotate ML-KEM public keys
				3. Tick dummy packets at 3-7s intervals
				4. Handle send, gossip and receive`,
		Example: "br start network_id",
		RunE: func(cmd *cobra.Command, args []string) error {
			ntwkID := args[0]

			// check if joined
			wd, err := os.Getwd()
			if err != nil {
				panic("can not get workdir")
			}
			pathToNtwk := path.Join(wd, "networks", ntwkID)
			if err := os.MkdirAll(filepath.Dir(pathToNtwk), 0750); err != nil {
				return fmt.Errorf("create parent dir: %w", err)
			}
			err = os.Mkdir(pathToNtwk, 0750)
			switch {
			case err == nil:
				// create dir successfully
			case !errors.Is(err, fs.ErrExist):
				return errors.New("the network isn't joined")
			default:
				return fmt.Errorf("check network dir: %w", err)
			}

			db, dedup, messages, msgids, nodes, pot, err := database.Open(database.Options{
				Path: pathToNtwk,
			})
			if err != nil || db == nil {
				return nil
			}
			defer db.Close()

			a.dedupDB = dedup
			a.messageDB = messages
			a.msgIDsDB = msgids
			a.nodesDB = nodes
			a.potDB = pot

			// read secret
			secretJson, err := os.ReadFile(filepath.Join(a.wd, "auths", "secret.json"))
			if err != nil {
				return err
			}
			if secretJson == nil {
				return errors.New("secret json is blank")
			}
			secret, err := UnmarshalJSONToNodeSecret(secretJson)
			if err != nil {
				return err
			}

			// create key manager
			kdf, err := factory.NewKeyDeriver(crypto.Argon2id)
			if err != nil {
				return err
			}

			signer44, pk44, err := factory.NewSigner(crypto.SignMLDSA44)
			if err != nil {
				return err
			}
			if signer44 == nil || pk44 == nil {
				return errors.New("failed to create signer44")
			}
			s44b, err := signer44.Bytes()
			if err != nil {
				return err
			}

			signer65, pk65, err := factory.NewSigner(crypto.SignMLDSA65)
			if err != nil {
				return err
			}
			if signer65 == nil || pk65 == nil {
				return errors.New("failed to create signer65")
			}
			s65b, err := signer65.Bytes()
			if err != nil {
				return err
			}

			curr := time.Now().UnixNano()
			blsKM := key_manage.NewKeyManager()
			// should place signkey, blskey in app structure
			// key manager is used to temp sign key, regenerate with func

			// finished key_manager init

			// start the top loop showed in Long

			return nil
		},
	}
}
