package commands

import (
	"strconv"

	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
)

type LPopCommand struct {
	redisStore domains.RedisStore
}

func NewLPopCommand(redisStore domains.RedisStore) *LPopCommand {
	return &LPopCommand{redisStore: redisStore}
}

func (c *LPopCommand) GetName() string {
	return "LPOP"
}

func (c *LPopCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 1 {
		return "-ERR wrong number of arguments for 'lpop' command\r\n"
	}

	key := cmd.Args[0]
	removeCountStr := "1" // Default to 1
	if len(cmd.Args) > 1 {
		removeCountStr = cmd.Args[1]
	}
	removeCount, err := strconv.Atoi(removeCountStr)
	if err != nil || removeCount < 1 {
		return "-ERR invalid count for 'lpop' command\r\n"
	}

	value, err := c.redisStore.LPop(key, removeCount)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	if len(value) == 0 {
		return "$-1\r\n" // Return -1 if the list is empty
	}

	// If only one element is popped, return it as a bulk string
	if len(value) == 1 {
		return "$" + strconv.Itoa(len(value[0])) + "\r\n" + value[0] + "\r\n"
	}

	// If multiple elements are popped, return them as an array of bulk strings
	response := "*" + strconv.Itoa(len(value)) + "\r\n"
	for _, v := range value {
		response += "$" + strconv.Itoa(len(v)) + "\r\n" + v + "\r\n"
	}
	return response
}
