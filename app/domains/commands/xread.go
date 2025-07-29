package commands

import (
	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

type XReadCommand struct {
	redisStore domains.RedisStore
}

func NewXReadCommand(redisStore domains.RedisStore) *XReadCommand {
	return &XReadCommand{redisStore: redisStore}
}

func (c *XReadCommand) GetName() string {
	return "XREAD"
}

func (c *XReadCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 3 {
		return "-ERR wrong number of arguments for 'xread' command\r\n"
	}

	// The first argument should be COUNT, STREAMS, or BLOCK
	// In this case, we assume STREAMS is the first argument

	streams := make([]string, 0)
	starts := make([]string, 0)

	// Because numbers of streams and numbers of start IDs should be equal
	halfLength := (len(cmd.Args) - 1) / 2
	for i := 1; i <= halfLength; i++ {
		streams = append(streams, cmd.Args[i])          // Stream key
		starts = append(starts, cmd.Args[i+halfLength]) // Start ID
	}

	entries, err := c.redisStore.XRead(streams, starts)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	if len(entries) == 0 {
		return "*0\r\n" // Return empty response if no entries found
	}

	result := utils.FormatStreamArrayWithStreamKey(entries)

	return result
}
