package utils

import (
	"strconv"
)

func ReverseArray[T any](arr []T) []T {
	reversed := make([]T, len(arr))
	for i, v := range arr {
		reversed[len(arr)-1-i] = v
	}
	return reversed
}

func FormatBulkString(value string) string {
	if value == "" {
		return "$-1\r\n"
	}
	return "$" + strconv.Itoa(len(value)) + "\r\n" + value + "\r\n"
}

func FormatSimpleString(value string) string {
	return "+" + value + "\r\n"
}

func FormatSimpleError(value string) string {
	return "-ERR " + value + "\r\n"
}

func FormatStreamArray(entries []map[string]string) string {
	if len(entries) == 0 {
		return "*0\r\n"
	}

	result := "*" + strconv.Itoa(len(entries)) + "\r\n" // Total number of entries
	for _, entry := range entries {
		entryId := entry["id"]
		delete(entry, "id")                                 // Remove the "id" field from the entry for formatting
		result += "*2\r\n"                                  // Each entry has 2 fields: ID and data
		result += FormatBulkString(entryId)                 // Format the entry ID
		result += "*" + strconv.Itoa(len(entry)*2) + "\r\n" // Length of the entry
		for key, value := range entry {
			result += FormatBulkString(key)   // Format key
			result += FormatBulkString(value) // Format value
		}
	}
	return result
}

func FormatStreamArrayWithStreamKey(streamWithEntries map[string][]map[string]string) string {
	if len(streamWithEntries) == 0 {
		return "*0\r\n"
	}

	result := "*" + strconv.Itoa(len(streamWithEntries)) + "\r\n" // Total number of streams
	for stream, entries := range streamWithEntries {
		result += "*2\r\n"                                  // Each stream has 2 fields: Stream key and entries
		result += FormatBulkString(stream)                  // Format the stream key
		result += "*" + strconv.Itoa(len(entries)) + "\r\n" // Number of entries
		for _, entry := range entries {
			entryId := entry["id"]
			delete(entry, "id")                                 // Remove the "id" field from the entry for formatting
			result += "*2\r\n"                                  // Each entry has 2 fields: ID and data
			result += FormatBulkString(entryId)                 // Format the entry ID
			result += "*" + strconv.Itoa(len(entry)*2) + "\r\n" // Length of the entry
			for key, value := range entry {
				result += FormatBulkString(key)   // Format key
				result += FormatBulkString(value) // Format value
			}
		}
	}

	return result
}
