package commands

import (
	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

type TypeCommand struct {
	redisStore domains.RedisStore
}

func NewTypeCommand(redisStore domains.RedisStore) *TypeCommand {
	return &TypeCommand{redisStore: redisStore}
}

func (c *TypeCommand) GetName() string {
	return "TYPE"
}

func (c *TypeCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) != 1 {
		return "-ERR wrong number of arguments for 'type' command\r\n"
	}

	key := cmd.Args[0]
	valueType, err := c.redisStore.Type(key)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	if valueType == "" {
		return "$-1\r\n" // Return -1 if the key does not exist
	}

	return utils.FormatSimpleString(valueType) // Return the type as a simple string
}
