package crypto

type KDFAlgo byte

const (
	Argon2id KDFAlgo = iota
)

type KeyDeriver interface {
	Derive(password, salt []byte, keyLen uint32) []byte
}
