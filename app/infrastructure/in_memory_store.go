package infrastructure

import (
	"fmt"
	"sync"
	"time"

	utils "github.com/codecrafters-io/redis-starter-go/app/utils"
)

type InMemoryStore struct {
	data    map[string]interface{} // Can store strings, slices, etc.
	expires map[string]time.Time
	mutex   sync.RWMutex
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		data:    make(map[string]interface{}),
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

	if strValue, ok := value.(string); ok {
		return strValue, nil
	}

	return "", fmt.Errorf("WRONGTYPE Operation GET against a key holding the wrong kind of value")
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

func (s *InMemoryStore) LPush(key string, elements ...string) (int, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.data[key]; !exists {
		s.data[key] = make([]string, 0) // Initialize as an empty slice if it doesn't exist
	}

	if list, ok := s.data[key].([]string); ok {
		fmt.Printf("DEBUG: Prepending elements %v to list at key '%s'\n", elements, key)
		list = append(utils.ReverseArray(elements), list...) // Prepend elements to the list
		s.data[key] = list
		return len(list), nil
	}

	return 0, fmt.Errorf("WRONGTYPE Operation LPUSH against a key holding the wrong kind of value")
}

func (s *InMemoryStore) RPush(key string, elements ...string) (int, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.data[key]; !exists {
		s.data[key] = make([]string, 0) // Initialize as an empty slice if it doesn't exist
	}

	if list, ok := s.data[key].([]string); ok {
		list = append(list, elements...)
		s.data[key] = list
		return len(list), nil
	}

	return 0, fmt.Errorf("WRONGTYPE Operation RPUSH against a key holding the wrong kind of value")
}

func (s *InMemoryStore) LRange(key string, start, stop int) ([]string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Handle non-existent key
	value, exists := s.data[key]
	if !exists {
		return []string{}, nil // Return empty array for non-existent key
	}

	list, ok := value.([]string)
	if !ok {
		return nil, fmt.Errorf("WRONGTYPE Operation LRANGE against a key holding the wrong kind of value")
	}

	listLen := len(list)

	// Handle negative indices
	if start < 0 {
		start = listLen + start
	}
	if stop < 0 {
		stop = listLen + stop
	}

	// Clamp bounds to valid range (Redis behavior)
	if start < 0 {
		start = 0
	}
	if start >= listLen {
		return []string{}, nil // start beyond list
	}
	if stop >= listLen {
		stop = listLen - 1 // Clamp to last index
	}
	if start > stop {
		return []string{}, nil // Invalid range
	}

	return list[start : stop+1], nil
}

func (s *InMemoryStore) LLen(key string) (int, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	value, exists := s.data[key]
	if !exists {
		return 0, nil // Return 0 for non-existent key
	}

	list, ok := value.([]string)
	if !ok {
		return 0, fmt.Errorf("WRONGTYPE Operation LLEN against a key holding the wrong kind of value")
	}

	return len(list), nil
}

func (s *InMemoryStore) LPop(key string, removeCount int) ([]string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	value, exists := s.data[key]
	if !exists {
		return make([]string, 0), nil // Return empty string for non-existent key
	}

	list, ok := value.([]string)
	if !ok {
		return make([]string, 0), fmt.Errorf("WRONGTYPE Operation LPOP against a key holding the wrong kind of value")
	}

	if len(list) == 0 {
		return make([]string, 0), nil // Return empty string if list is empty
	}

	if removeCount > len(list) {
		return list, nil
	}

	poppedValue := make([]string, removeCount)

	for i := range removeCount {
		poppedValue[i] = list[i]
	}
	list = list[removeCount:] // Remove the first element
	s.data[key] = list

	return poppedValue, nil
}
