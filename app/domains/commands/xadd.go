package commands

import (
	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

type XAddCommand struct {
	redisStore domains.RedisStore
}

func NewXAddCommand(redisStore domains.RedisStore) *XAddCommand {
	return &XAddCommand{redisStore: redisStore}
}

func (c *XAddCommand) GetName() string {
	return "XADD"
}

func (c *XAddCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 4 {
		return "-ERR wrong number of arguments for 'type' command\r\n"
	}

	args := cmd.Args
	stream := args[0]
	fields := make(map[string]string)

	// Command format:  redis-cli XADD stream_key 1526919030474-0 temperature 36 humidity 95
	for i := 1; i < len(args); i = i + 3 {
		if i+1 >= len(args) {
			return "-ERR wrong number of arguments for 'xadd' command\r\n"
		}
		entryId := args[i]
		fields["id"] = entryId        // Use the provided entry ID
		fields[args[i+1]] = args[i+2] // Add the field and its value
	}

	id, err := c.redisStore.XAdd(stream, fields)
	if err != nil {
		return utils.FormatSimpleError(err.Error())
	}

	return utils.FormatBulkString(id) // Return the ID of the new entry as a bulk string
}
