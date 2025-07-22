package infrastructure

import (
	"fmt"
	"sync"
	"time"
)

type InMemoryStore struct {
	data    map[string]string
	expires map[string]time.Time
	mutex   sync.RWMutex
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		data:    make(map[string]string),
		expires: make(map[string]time.Time),
	}
}

func (s *InMemoryStore) Get(key string) (string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Check if the key has expired
	if expiry, exists := s.expires[key]; exists {
		fmt.Printf("Checking expiry for key '%s': %s\n", key, expiry.Format(time.RFC3339))
		fmt.Printf("Current time: %s\n", time.Now().Format(time.RFC3339))
		if time.Now().After(expiry) { // Check if current time is after expiry
			delete(s.data, key)
			delete(s.expires, key)
			return "", nil // or return an error if preferred
		}
	} else {
		fmt.Printf("No expiry set for key '%s'\n", key)
	}

	value, exists := s.data[key]
	if !exists {
		return "", nil // or return an error if preferred
	}
	return value, nil
}

func (s *InMemoryStore) Set(key string, value string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.data[key] = value
	delete(s.expires, key) // Clear any existing expiry for this key
	return nil             // or return an error if preferred
}

func (s *InMemoryStore) SetWithExpiry(key string, value string, expiry int64) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.data[key] = value
	s.expires[key] = time.Now().Add(time.Duration(expiry) * time.Millisecond) // Convert milliseconds to time.Duration

	fmt.Printf("Setting key '%s' with value '%s' and expiry at %s\n",
		key, value, s.expires[key].Format(time.RFC3339))

	return nil // or return an error if preferred
}
