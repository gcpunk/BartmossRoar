package factory

import (
	"fmt"

	"github.com/erashaperavm/BartmossRoar/core/crypto"
	"github.com/erashaperavm/BartmossRoar/core/crypto/kdf"
)

func NewKeyDeriver(algo crypto.KDFAlgo) (crypto.KeyDeriver, error) {
	switch algo {
	case crypto.Argon2id:
		return &kdf.Argon2{
			Time:    1,
			Memory:  2 * 1024 * 1024,
			Threads: 4,
		}, nil
	default:
		return nil, fmt.Errorf("unknown kdf algo: %d", algo)
	}
}
