package message

// gob encoder and decoder can reuse by sync pool? todo

import (
	"bytes"
	"encoding/gob"
	"errors"

	"github.com/erashaperavm/BartmossRoar/core/crypto"
)

type SyncSignKey struct {
	Algo crypto.SignAlgo
	Key []byte
}

func (ssk *SyncSignKey) MarshalToBytes() ([]byte, error) {
	var b bytes.Buffer 
	enc := gob.NewEncoder(&b)
	if ssk == nil {
		return nil, errors.New("The pointer to SyncSignKey should not be nil.")
	}
	err := enc.Encode(ssk)
	if err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func UnmarshalToSyncSignKey(b []byte) (SyncSignKey, error) {
	r := bytes.NewReader(b)
	dec := gob.NewDecoder(r)
	var ssk SyncSignKey
}