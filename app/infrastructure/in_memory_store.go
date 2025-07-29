package infrastructure

import (
	"fmt"
	"sync"

	stores "github.com/codecrafters-io/redis-starter-go/app/domains/stores"
)

type InMemoryStore struct {
	stringStore *stores.InMemoryStringStore
	listStore   *stores.InMemoryListStore
	streamStore *stores.InMemoryStreamStore
	keyTypes    map[string]string // Track what type each key is
	mutex       sync.RWMutex
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		stringStore: stores.NewInMemoryStringStore(),
		listStore:   stores.NewInMemoryListStore(),
		streamStore: stores.NewInMemoryStreamStore(),
		keyTypes:    make(map[string]string),
	}
}

// Delegate to appropriate store
func (r *InMemoryStore) Get(key string) (string, error) {
	keyType := r.getKeyType(key)
	if keyType != "string" && keyType != "" {
		return "", fmt.Errorf("WRONGTYPE Operation GET against a key holding the wrong kind of value")
	}
	return r.stringStore.Get(key)
}

func (r *InMemoryStore) Set(key, value string) error {
	r.setKeyType(key, "string")
	return r.stringStore.Set(key, value)
}

func (r *InMemoryStore) SetWithExpiry(key, value string, expiry int64) error {
	r.setKeyType(key, "string")
	return r.stringStore.SetWithExpiry(key, value, expiry)
}

func (r *InMemoryStore) LPush(key string, elements ...string) (int, error) {
	r.setKeyType(key, "list")
	return r.listStore.LPush(key, elements...)
}

func (r *InMemoryStore) RPush(key string, elements ...string) (int, error) {
	r.setKeyType(key, "list")
	return r.listStore.RPush(key, elements...)
}

func (r *InMemoryStore) LRange(key string, start, stop int) ([]string, error) {
	return r.listStore.LRange(key, start, stop)
}

func (r *InMemoryStore) LLen(key string) (int, error) {
	return r.listStore.LLen(key)
}

func (r *InMemoryStore) LPop(key string, removeCount int) ([]string, error) {
	return r.listStore.LPop(key, removeCount)
}

func (r *InMemoryStore) BLPop(key string, timeOut int64) (string, error) {
	return r.listStore.BLPop(key, timeOut)
}

func (r *InMemoryStore) XAdd(stream string, fields map[string]string) (string, error) {
	r.setKeyType(stream, "stream")
	return r.streamStore.XAdd(stream, fields)
}

func (r *InMemoryStore) XRange(stream string, start, end string) ([]map[string]string, error) {
	return r.streamStore.XRange(stream, start, end)
}

func (r *InMemoryStore) XRead(streams string, start string) (map[string][]map[string]string, error) {
	r.setKeyType(streams, "stream")
	return r.streamStore.XRead(streams, start)
}

func (r *InMemoryStore) Type(key string) (string, error) {
	keyType := r.getKeyType(key)
	if keyType == "" {
		return "none", nil
	}
	return keyType, nil
}

func (r *InMemoryStore) getKeyType(key string) string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return r.keyTypes[key]
}

func (r *InMemoryStore) setKeyType(key, keyType string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.keyTypes[key] = keyType
}
