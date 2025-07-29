package domains

import (
	"fmt"
	"time"
)

type StreamEntryId struct {
	TimestampInMillis int64
	Sequence          int64
}

func NewStreamEntryId(timestampInMillis int64, sequence int64) StreamEntryId {
	return StreamEntryId{
		TimestampInMillis: timestampInMillis,
		Sequence:          sequence,
	}
}

func (id StreamEntryId) String() string {
	return fmt.Sprintf("%d-%d", id.TimestampInMillis, id.Sequence)
}

func ParseWildCardStreamEntryId(entryId string, prevEntityId *StreamEntryId) (StreamEntryId, error) {
	// Fully wildcard entry ID
	if entryId == "*" {
		currentTime := time.Now().UnixMilli()
		if prevEntityId == nil || currentTime > prevEntityId.TimestampInMillis {
			return NewStreamEntryId(currentTime, 0), nil
		}
		return NewStreamEntryId(prevEntityId.TimestampInMillis, prevEntityId.Sequence+1), nil
	}

	// Partial wildcard entry ID
	var timestampInMillis int64
	var sequence string

	_, err := fmt.Sscanf(entryId, "%d-%s", &timestampInMillis, &sequence)
	if err != nil {
		return StreamEntryId{}, fmt.Errorf("invalid stream entry ID format: %s", entryId)
	}

	if prevEntityId == nil {
		if timestampInMillis <= 0 {
			return NewStreamEntryId(0, 1), nil
		}
		return NewStreamEntryId(timestampInMillis, 0), nil
	}
	if timestampInMillis > prevEntityId.TimestampInMillis {
		return NewStreamEntryId(timestampInMillis, 0), nil
	}
	return NewStreamEntryId(timestampInMillis, prevEntityId.Sequence+1), nil
}

func ParseStreamEntryId(entryId string) (StreamEntryId, error) {
	var timestampInMillis, sequence int64
	_, err := fmt.Sscanf(entryId, "%d-%d", &timestampInMillis, &sequence)
	if err != nil {
		return StreamEntryId{}, fmt.Errorf("invalid stream entry ID format: %s", entryId)
	}

	if timestampInMillis <= 0 && sequence <= 0 {
		return StreamEntryId{}, fmt.Errorf("The ID specified in XADD must be greater than 0-0")
	}

	return NewStreamEntryId(timestampInMillis, sequence), nil
}

func IsAfter(entryId1, entryId2 StreamEntryId) bool {
	if entryId1.TimestampInMillis > entryId2.TimestampInMillis {
		return true
	} else if entryId1.TimestampInMillis == entryId2.TimestampInMillis {
		return entryId1.Sequence > entryId2.Sequence
	}
	return false
}

func IsEqualOrAfter(entryId1, entryId2 StreamEntryId) bool {
	if entryId1.TimestampInMillis > entryId2.TimestampInMillis {
		return true
	} else if entryId1.TimestampInMillis == entryId2.TimestampInMillis {
		return entryId1.Sequence >= entryId2.Sequence
	}
	return false
}

func IsBefore(entryId1, entryId2 StreamEntryId) bool {
	if entryId1.TimestampInMillis < entryId2.TimestampInMillis {
		return true
	} else if entryId1.TimestampInMillis == entryId2.TimestampInMillis {
		return entryId1.Sequence < entryId2.Sequence
	}
	return false
}

func IsBeforeOrEqual(entryId1, entryId2 StreamEntryId) bool {
	if entryId1.TimestampInMillis < entryId2.TimestampInMillis {
		return true
	} else if entryId1.TimestampInMillis == entryId2.TimestampInMillis {
		return entryId1.Sequence <= entryId2.Sequence
	}
	return false
}
