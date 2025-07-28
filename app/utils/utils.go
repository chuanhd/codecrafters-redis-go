package utils

import "strconv"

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
