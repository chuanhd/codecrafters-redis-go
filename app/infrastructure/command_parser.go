package infrastructure

import (
	"bufio"
	"fmt"
	"io"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/domains"
)

// RESPCommandParser implements the CommandParser interface for Redis Serialization Protocol (RESP)
type RESPCommandParser struct {
	reader *bufio.Reader
}

func NewRESPCommandParser(reader *bufio.Reader) *RESPCommandParser {
	return &RESPCommandParser{reader: reader}
}

func (p *RESPCommandParser) readLine() (string, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	// Remove \r\n or just \n
	if len(line) >= 2 && line[len(line)-2:] == "\r\n" {
		line = line[:len(line)-2]
	} else if len(line) >= 1 && line[len(line)-1:] == "\n" {
		line = line[:len(line)-1]
	}

	return line, nil
}

/**
* ParseBulkString reads a bulk string from the RESP protocol. ($<length>\r\n<value>\r\n)
* A bulk string starts with a '$' followed by the length of the string,
* then the string itself, and ends with '\r\n'.
* If the length is -1, it indicates a null bulk string.
* Returns the string without the leading '$' and trailing '\r\n'.
* If an error occurs, it returns an empty string and the error.
* Example: $6\r\nfoobar\r\n returns "foobar".
 */
func (p *RESPCommandParser) ParseBulkString() (string, error) {
	// Read the length line $<length>\r\n
	line, err := p.readLine()
	if err != nil {
		return "", err
	}

	if len(line) < 2 || line[0] != '$' {
		return "", fmt.Errorf("invalid bulk string format: %s", line)
	}

	// Parse the length
	lengStr := line[1:] // Skip the '$'
	length, err := strconv.Atoi(lengStr)
	if err != nil {
		return "", fmt.Errorf("invalid bulk string length: %s", lengStr)
	}

	if length == -1 {
		return "", nil // Null bulk string
	}

	// Read exactly 'length' bytes of data
	data := make([]byte, length)
	_, err = io.ReadFull(p.reader, data)
	if err != nil {
		return "", fmt.Errorf("error reading bulk string data: %w", err)
	}

	// Read the trailing and discard \r\n
	p.reader.ReadByte() // Read '\r'
	p.reader.ReadByte() // Read '\n'

	return string(data), nil
}

/***
* ParseArray reads a RESP array. An array starts with '*' followed by the number of elements,
* then each element can be a bulk string or another array. (*<count>\r\n<element1><element2>...)
* For example: *2\r\n$3\r\nfoo\r\n$3\r\nbar\r\n
* This represents an array with two elements: "foo" and "bar".
 */
func (p *RESPCommandParser) ParseArray() (*domains.Command, error) {
	// Read the count line *<count>\r\n
	line, err := p.readLine()
	if err != nil {
		return nil, err
	}
	fmt.Printf("DEBUG: Read array line: %s\n", line)
	if len(line) < 2 || line[0] != '*' {
		return nil, fmt.Errorf("invalid array format: %s", line)
	}

	// Parse the count
	countStr := line[1:] // Skip the '*'
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return nil, fmt.Errorf("invalid array count: %s", countStr)
	}

	if count <= 0 {
		return nil, fmt.Errorf("empty array count: %d", count)
	}

	// Read each element in the array
	args := make([]string, 0, count)
	for i := range count {
		element, err := p.ParseBulkString()
		if err != nil {
			return nil, fmt.Errorf("error parsing array element %d: %w", i, err)
		}
		args = append(args, element)
	}

	return &domains.Command{
		Name: args[0],  // The first element is the command name
		Args: args[1:], // The rest are the arguments
	}, nil
}

func (p *RESPCommandParser) ParseCommand() (*domains.Command, error) {
	// Peek at the first byte instead of consuming it
	firstByte, err := p.reader.Peek(1)
	if err != nil {
		return nil, fmt.Errorf("error reading command type: %w", err)
	}

	switch firstByte[0] {
	case '*':
		// It's an array, parse it
		return p.ParseArray()
	case '$':
		// It's a bulk string, parse it
		bulkString, err := p.ParseBulkString()
		if err != nil {
			return nil, fmt.Errorf("error parsing bulk string: %w", err)
		}
		return &domains.Command{
			Name: bulkString, // The bulk string is the command name
			Args: []string{}, // No arguments for a single bulk string command
		}, nil
	default:
		return nil, fmt.Errorf("unknown command type: %c", firstByte)
	}
}
