package stores

import (
	"fmt"
	"strings"
	"sync"

	"github.com/codecrafters-io/redis-starter-go/app/domains"
)

type InMemoryStreamStore struct {
	data  map[string][]map[string]string
	mutex sync.RWMutex
}

func NewInMemoryStreamStore() *InMemoryStreamStore {
	return &InMemoryStreamStore{
		data: make(map[string][]map[string]string),
	}
}

func (s *InMemoryStreamStore) XAdd(stream string, fields map[string]string) (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.data[stream]; !exists {
		s.data[stream] = make([]map[string]string, 0) // Initialize as an empty slice if it doesn't exist
	}

	strList := s.data[stream] // Get the existing stream data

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

func (s *InMemoryStreamStore) XRange(stream string, start, end string) ([]map[string]string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if _, exists := s.data[stream]; !exists {
		return nil, nil // Return empty slice if stream does not exist
	}

	// Parse start and end as timestamps
	startEntry, err := domains.ParseStreamEntryId(start)
	if err != nil {
		return nil, fmt.Errorf("invalid start entry: %s", start)
	}
	endEntry, err := domains.ParseStreamEntryId(end)
	if err != nil {
		return nil, fmt.Errorf("invalid end entry: %s", end)
	}

	strList := s.data[stream] // Get the existing stream data

	var result []map[string]string
	for _, entry := range strList {
		entryIdStr := entry["id"]
		entryId, err := domains.ParseStreamEntryId(entryIdStr)
		if err != nil {
			fmt.Printf("Error parsing entry ID %s: %v\n", entryIdStr, err)
			continue
		}
		fmt.Printf("DEBUG: Checking entry ID %v against range [%v, %v]\n", entryId, startEntry, endEntry)
		fmt.Printf("DEBUG: isBeforeOrEqual: %v, isEqualOrAfter: %v\n",
			domains.IsBeforeOrEqual(entryId, endEntry), domains.IsEqualOrAfter(entryId, startEntry))
		if domains.IsBeforeOrEqual(entryId, endEntry) && domains.IsEqualOrAfter(entryId, startEntry) {
			result = append(result, entry) // Add entry to result if it falls within the range
		}
	}

	return result, nil
}
