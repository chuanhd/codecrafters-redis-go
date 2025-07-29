package stores

import (
	"fmt"
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

type InMemoryListStore struct {
	data      map[string][]string
	waitChans map[string][]chan string
	mutex     sync.RWMutex
}

func NewInMemoryListStore() *InMemoryListStore {
	return &InMemoryListStore{
		data:      make(map[string][]string),
		waitChans: make(map[string][]chan string),
	}
}

func (s *InMemoryListStore) LPush(key string, elements ...string) (int, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.data[key]; !exists {
		s.data[key] = make([]string, 0) // Initialize as an empty slice if it doesn't exist
	}

	fmt.Printf("DEBUG: Prepending elements %v to list at key '%s'\n", elements, key)
	list := s.data[key]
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

func (s *InMemoryListStore) RPush(key string, elements ...string) (int, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.data[key]; !exists {
		s.data[key] = make([]string, 0) // Initialize as an empty slice if it doesn't exist
	}

	list := s.data[key] // Get the existing list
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

func (s *InMemoryListStore) LRange(key string, start, stop int) ([]string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Handle non-existent key
	list, exists := s.data[key]
	if !exists {
		return []string{}, nil // Return empty array for non-existent key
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

func (s *InMemoryListStore) LLen(key string) (int, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	list, exists := s.data[key]
	if !exists {
		return 0, nil // Return 0 for non-existent key
	}

	return len(list), nil
}

func (s *InMemoryListStore) LPop(key string, removeCount int) ([]string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	list, exists := s.data[key]
	if !exists {
		return make([]string, 0), nil // Return empty string for non-existent key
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

func (s *InMemoryListStore) BLPop(key string, timeOut int64) (string, error) {
	// Try immediate pop first
	if value, found := s.tryImmediatePop(key); found {
		return value, nil
	}

	// No data available - wait for it
	return s.waitForData(key, timeOut)
}

func (s *InMemoryListStore) tryImmediatePop(key string) (string, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if list, exists := s.data[key]; exists {
		value := list[0]
		s.data[key] = list[1:] // Remove the first element
		return value, true
	}
	return "", false
}

// Helper: Wait for data to become available
func (s *InMemoryListStore) waitForData(key string, timeOut int64) (string, error) {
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

func (s *InMemoryListStore) registerWaiter(key string, waitChan chan string) {
	s.mutex.Lock()
	defer s.mutex.Unlock() // ✅ Safe defer

	s.waitChans[key] = append(s.waitChans[key], waitChan)
}

func (s *InMemoryListStore) cleanupWaiter(key string, waitChan chan string) {
	s.mutex.Lock()
	defer s.mutex.Unlock() // ✅ Safe defer

	s.removeWaiter(key, waitChan)
}

// Helper function to remove a specific waiter channel
func (s *InMemoryListStore) removeWaiter(key string, targetChan chan string) {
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
