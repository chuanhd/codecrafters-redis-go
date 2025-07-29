package stores

import (
	"sync"
	"time"
)

type InMemoryStringStore struct {
	data    map[string]string
	expires map[string]time.Time
	mutex   sync.RWMutex
}

func NewInMemoryStringStore() *InMemoryStringStore {
	return &InMemoryStringStore{
		data:    make(map[string]string),
		expires: make(map[string]time.Time),
	}
}

func (s *InMemoryStringStore) Get(key string) (string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Handle expiry logic
	if expiry, exists := s.expires[key]; exists && time.Now().After(expiry) {
		delete(s.data, key)
		delete(s.expires, key)
		return "", nil
	}

	value, exists := s.data[key]
	if !exists {
		return "", nil
	}

	return value, nil
}

func (s *InMemoryStringStore) Set(key, value string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.data[key] = value
	delete(s.expires, key)
	return nil
}

func (s *InMemoryStringStore) SetWithExpiry(key, value string, expiry int64) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.data[key] = value
	s.expires[key] = time.Now().Add(time.Duration(expiry) * time.Millisecond)
	return nil
}
