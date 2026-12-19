package key_manage

import (
	"crypto/rand"
	"sync"
	"time"

	"github.com/erashaperavm/BartmossRoar/core/crypto"
)

type KeyManager struct {
	Keys  []SingleKey
	Mutex sync.RWMutex
}

type SingleKey struct {
	Key        []byte
	Deadline   int64 // when time.Now().UnixNano() > Deadline, the key is expired
	UsedTimes  int8  // when usedTimes > limitation, the key is expired
	Limitation int8  // the limitation of usedTimes
}

func NewKeyManager() *KeyManager {
	return &KeyManager{
		Keys: make([]SingleKey, 0),
	}
}

func (km *KeyManager) AddKey(key []byte, validDuration time.Duration, limitation int8) {
	km.Mutex.Lock()
	defer km.Mutex.Unlock()

	km.Keys = append(km.Keys, SingleKey{
		Key:        key,
		Deadline:   time.Now().Add(validDuration).UnixNano(),
		UsedTimes:  0,
		Limitation: limitation,
	})
}

func (km *KeyManager) GetOneRandomValidKey() *SingleKey {
	km.Mutex.RLock()
	defer km.Mutex.RUnlock()

	validKeys := make([]SingleKey, 0)
	now := time.Now().UnixNano()
	for _, singleKey := range km.Keys {
		if now <= singleKey.Deadline && singleKey.UsedTimes < singleKey.Limitation {
			validKeys = append(validKeys, singleKey)
		}
	}
	if len(validKeys) == 0 {
		return nil
	}

	// Return a random valid key
	target := validKeys[rand.Intn(len(validKeys))]
	target.UsedTimes++
	return &target
}

func (km *KeyManager) RemoveExpiredKeys() {
	km.Mutex.Lock()
	defer km.Mutex.Unlock()

	now := time.Now().UnixNano()
	newKeys := make([]SingleKey, 0)
	for _, singleKey := range km.Keys {
		if now <= singleKey.Deadline && singleKey.UsedTimes < singleKey.Limitation {
			newKeys = append(newKeys, singleKey)
		}
	}
	km.Keys = newKeys
}

func (km *KeyManager) IncrementUsedTimes(key []byte) {
	km.Mutex.Lock()
	defer km.Mutex.Unlock()

	for i := range km.Keys {
		if string(km.Keys[i].Key) == string(key) {
			km.Keys[i].UsedTimes++
			break
		}
	}
}

func (km *KeyManager) Fresh(kdf crypto.KeyDeriver, key []byte, validDuration time.Duration, limitation int8, require int8) {
	for i := 0; i < int(require); i++ {
		salt := make([]byte, 16)
		rand.Read(salt)
		newKey := kdf.Derive(key, []byte(time.Now().String()), 32)
		km.AddKey(newKey, validDuration, limitation)
	}
}
