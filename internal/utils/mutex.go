package utils

import "sync"

// KeyedMutex allows locking by arbitrary string keys (e.g., product or customer IDs).
type KeyedMutex struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func NewKeyedMutex() *KeyedMutex {
	return &KeyedMutex{locks: make(map[string]*sync.Mutex)}
}

func (km *KeyedMutex) get(key string) *sync.Mutex {
	km.mu.Lock()
	defer km.mu.Unlock()
	if l, ok := km.locks[key]; ok {
		return l
	}
	l := &sync.Mutex{}
	km.locks[key] = l
	return l
}

func (km *KeyedMutex) Lock(key string) {
	km.get(key).Lock()
}

func (km *KeyedMutex) Unlock(key string) {
	km.get(key).Unlock()
}
