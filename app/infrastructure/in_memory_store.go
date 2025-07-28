package infrastructure

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/domains"
	utils "github.com/codecrafters-io/redis-starter-go/app/utils"
)

type InMemoryStore struct {
	data      map[string]any // Can store strings, slices, etc.
	expires   map[string]time.Time
	mutex     sync.RWMutex
	waitChans map[string][]chan string // For blocking operations like BLPOP
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		data:      make(map[string]interface{}),
		expires:   make(map[string]time.Time),
		waitChans: make(map[string][]chan string),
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

func (s *InMemoryStore) Type(key string) (string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	value, exists := s.data[key]
	if !exists {
		return "none", nil // Return "none" if the key does not exist
	}

	switch value.(type) {
	case string:
		return "string", nil
	case []string:
		return "list", nil
	case []map[string]string:
		return "stream", nil
	default:
		return "unknown", fmt.Errorf("WRONGTYPE Operation TYPE against a key holding the wrong kind of value")
	}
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

		if waiters := s.waitChans[key]; len(waiters) > 0 {
			// Notify the first waiter with the new element
			firstWaiter := waiters[0]      // Get first waiter
			firstWaiter <- list[0]         // Send data to first waiter
			s.waitChans[key] = waiters[1:] // Remove first waiter from queue

			// Only delete the key if no more waiters
			if len(s.waitChans[key]) == 0 {
				delete(s.waitChans, key)
			} // Clear waiters after notifying
		}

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

		if waiters := s.waitChans[key]; len(waiters) > 0 {
			// Notify the first waiter with the new element
			firstWaiter := waiters[0]      // Get first waiter
			firstWaiter <- list[0]         // Send data to first waiter
			s.waitChans[key] = waiters[1:] // Remove first waiter from queue

			// Only delete the key if no more waiters
			if len(s.waitChans[key]) == 0 {
				delete(s.waitChans, key)
			} // Clear waiters after notifying
		}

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

func (s *InMemoryStore) BLPop(key string, timeOut int64) (string, error) {
	// Try immediate pop first
	if value, found := s.tryImmediatePop(key); found {
		return value, nil
	}

	// No data available - wait for it
	return s.waitForData(key, timeOut)
}

func (s *InMemoryStore) tryImmediatePop(key string) (string, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if list, exists := s.data[key]; exists {
		if strList, ok := list.([]string); ok && len(strList) > 0 {
			value := strList[0]
			s.data[key] = strList[1:] // Remove the first element
			return value, true
		}
	}
	return "", false
}

// Helper: Wait for data to become available
func (s *InMemoryStore) waitForData(key string, timeOut int64) (string, error) {
	waitChan := make(chan string)

	// Register waiter (uses defer safely)
	s.registerWaiter(key, waitChan)

	// Wait with timeout
	if timeOut == 0 {
		return <-waitChan, nil
	}

	select {
	case value := <-waitChan:
		return value, nil
	case <-time.After(time.Duration(timeOut) * time.Millisecond):
		s.cleanupWaiter(key, waitChan)
		return "", nil
	}
}

func (s *InMemoryStore) registerWaiter(key string, waitChan chan string) {
	s.mutex.Lock()
	defer s.mutex.Unlock() // ✅ Safe defer

	s.waitChans[key] = append(s.waitChans[key], waitChan)
}

func (s *InMemoryStore) cleanupWaiter(key string, waitChan chan string) {
	s.mutex.Lock()
	defer s.mutex.Unlock() // ✅ Safe defer

	s.removeWaiter(key, waitChan)
}

// Helper function to remove a specific waiter channel
func (s *InMemoryStore) removeWaiter(key string, targetChan chan string) {
	waiters := s.waitChans[key]
	for i, ch := range waiters {
		if ch == targetChan {
			s.waitChans[key] = append(waiters[:i], waiters[i+1:]...)
			close(targetChan) // Close the channel to prevent goroutine leak
			break
		}
	}
	if len(s.waitChans[key]) == 0 {
		delete(s.waitChans, key)
	}
}

// Stream methods
func (s *InMemoryStore) XAdd(stream string, fields map[string]string) (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.data[stream]; !exists {
		s.data[stream] = make([]map[string]string, 0) // Initialize as an empty slice if it doesn't exist
	}

	if strList, ok := s.data[stream].([]map[string]string); ok {
		if len(strList) > 0 {
			prevEntry := strList[len(strList)-1]
			prevEntryId, err := domains.ParseStreamEntryId(prevEntry["id"])
			if err != nil {
				return "", err
			}
			if strings.Contains(fields["id"], "*") {
				// First parse the previous entry's ID from the map

				newEntryId, err := domains.ParseWildCardStreamEntryId(fields["id"], &prevEntryId)
				if err != nil {
					return "", err
				}
				fields["id"] = newEntryId.String() // Update the ID with the new entry
			} else {

				newEntryId, err := domains.ParseStreamEntryId(fields["id"])
				if err != nil {
					return "", err
				}

				if !domains.IsAfter(newEntryId, prevEntryId) {
					return "", fmt.Errorf("The ID specified in XADD is equal or smaller than the target stream top item")
				}
			}
		} else {
			if strings.Contains(fields["id"], "*") {
				// First parse the previous entry's ID from the map
				newEntryId, err := domains.ParseWildCardStreamEntryId(fields["id"], nil)
				if err != nil {
					return "", err
				}
				fields["id"] = newEntryId.String() // Update the ID with the new entry
			}
		}

		strList = append(strList, fields) // Add new entry to the stream
		s.data[stream] = strList
		entryId := fields["id"] // Use the provided entry ID

		return entryId, nil // Return a dummy ID for now (Redis uses a more complex ID format)
	}

	return "", fmt.Errorf("WRONGTYPE Operation XADD against a key holding the wrong kind of value")
}
