package commands

import (
	"strconv"

	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

type BLPopCommand struct {
	redisStore domains.RedisStore
}

func NewBLPopCommand(redisStore domains.RedisStore) *BLPopCommand {
	return &BLPopCommand{redisStore: redisStore}
}

func (c *BLPopCommand) GetName() string {
	return "BLPOP"
}

func (c *BLPopCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 2 {
		return "-ERR wrong number of arguments for 'blpop' command\r\n"
	}

	key := cmd.Args[0]
	timeOutStr := cmd.Args[1]
	timeOut, err := strconv.ParseFloat(timeOutStr, 64)
	if err != nil {
		return "-ERR invalid timeout for 'blpop' command\r\n"
	}

	value, err := c.redisStore.BLPop(key, int64(timeOut*1000)) // Convert seconds to milliseconds
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	if value == "" {
		return "$-1\r\n" // Return -1 if the list is empty
	}

	response := "*2\r\n" + utils.FormatBulkString(key) + utils.FormatBulkString(value)

	return response
}
