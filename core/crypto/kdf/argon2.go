package kdf

import "golang.org/x/crypto/argon2"

type Argon2 struct {
	Time    uint32
	Memory  uint32
	Threads uint8
}

func (a *Argon2) Derive(password, salt []byte, keyLen uint32) []byte {
	return argon2.IDKey(password, salt, a.Time, a.Memory, a.Threads, keyLen)
}
