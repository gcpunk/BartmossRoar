package key_manage

import (
	cryptorand "crypto/rand"
	"math/rand"
	"sync"
	"time"

	"github.com/erashaperavm/BartmossRoar/core/crypto"
)

type KeyName = byte

const (
	BlsKey    KeyName = iota // Deadline: += 60 min
	SignKey44                // Deadline: 一次 start 一个
	SignKey65                // Deadline: 一次 start 一个
	SignKey87                // Deadline: Forever
	// can add more key types here
)

type KeyManager struct {
	TempKeys []SingleKey
	Mutex    sync.RWMutex
}

type SingleKey struct {
	Key        []byte
	Deadline   int64 // when time.Now().UnixNano() >= Deadline, the key is expired
	UsedTimes  int8  // when usedTimes >= limitation, the key is expired
	Limitation int8  // the limitation of usedTimes
}

type MainKey struct {
	Key      []byte
	KeyType  KeyName
	Deadline int64 // when usedTimes >= limitation, the key is expired
}

func NewKeyManager() *KeyManager {
	return &KeyManager{
		TempKeys: make([]SingleKey, 0),
	}
}

// AddKey adds a new key to the KeyManager with the specified valid duration and usage limitation.
// key: The key to be added.
// validDuration: The duration for which the key will be valid.
// limitation: The maximum number of times the key can be used before it is considered expired.
func (km *KeyManager) AddKey(key []byte, validDuration time.Duration, limitation int8) {
	km.Mutex.Lock()
	defer km.Mutex.Unlock()

	km.TempKeys = append(km.TempKeys, SingleKey{
		Key:        key,
		Deadline:   time.Now().Add(validDuration).UnixNano(),
		UsedTimes:  0,
		Limitation: limitation,
	})
}

func (km *KeyManager) GetOneRandomValidKey() []byte {
	km.Mutex.RLock()
	defer km.Mutex.RUnlock()

	validKeys := make([]SingleKey, 0)
	now := time.Now().UnixNano()
	for _, singleKey := range km.TempKeys {
		if now < singleKey.Deadline && singleKey.UsedTimes < singleKey.Limitation {
			validKeys = append(validKeys, singleKey)
		}
	}
	if len(validKeys) == 0 {
		return nil
	}

	// Return a random valid key
	target := validKeys[rand.Intn(len(validKeys))]
	target.UsedTimes++
	return target.Key
}

func (km *KeyManager) RemoveExpiredKeys() {
	km.Mutex.Lock()
	defer km.Mutex.Unlock()

	now := time.Now().UnixNano()
	newKeys := make([]SingleKey, 0)
	for _, singleKey := range km.TempKeys {
		if now < singleKey.Deadline && singleKey.UsedTimes < singleKey.Limitation {
			newKeys = append(newKeys, singleKey)
		}
	}
	km.TempKeys = newKeys
}

// FreshWithKDF generates new keys using the provided KeyDeriver and adds them to the KeyManager.
// kdf: The KeyDeriver used to derive new keys from the provided key.
// key: The base key used for deriving new keys.
// validDuration: The duration for which the new keys will be valid.
// limitation: The maximum number of times a key can be used before it is considered expired.
// require: The number of new keys to generate and add to the KeyManager.
// keyLen: The length of the derived keys.
func (km *KeyManager) FreshWithKDF(kdf crypto.KeyDeriver, key []byte, validDuration time.Duration, limitation int8, require int8, keyLen uint32) {
	for i := 0; i < int(require); i++ {
		salt := make([]byte, 16)
		cryptorand.Read(salt) // this never return error, so ignore it
		newKey := kdf.Derive(key, salt, keyLen)
		km.AddKey(newKey, validDuration, limitation)
	}
}

// FreshWithGivenFunc choose to generate all-new keypair
func (km *KeyManager) FreshWithGivenFunc() // todo
