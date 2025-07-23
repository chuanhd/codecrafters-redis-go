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
	value, err := c.redisStore.LPop(key)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	if value == "" {
		return "$-1\r\n" // Return -1 if the list is empty
	}

	return "$" + strconv.Itoa(len(value)) + "\r\n" + value + "\r\n"
}
