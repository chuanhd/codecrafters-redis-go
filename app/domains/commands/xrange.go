package commands

import (
	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

type XRangeCommand struct {
	redisStore domains.RedisStore
}

func NewXRangeCommand(redisStore domains.RedisStore) *XRangeCommand {
	return &XRangeCommand{redisStore: redisStore}
}

func (c *XRangeCommand) GetName() string {
	return "XRANGE"
}

func (c *XRangeCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 3 {
		return "-ERR wrong number of arguments for 'xrange' command\r\n"
	}

	stream := cmd.Args[0]
	start := cmd.Args[1]
	end := cmd.Args[2]

	entries, err := c.redisStore.XRange(stream, start, end)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	if len(entries) == 0 {
		return "*0\r\n" // Return empty response if no entries found
	}

	result := utils.FormatStreamArray(entries)

	return result
}
