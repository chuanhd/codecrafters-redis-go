package commands

import (
	"strconv"

	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
)

type GetCommand struct {
	store domains.RedisStore
}

func NewGetCommand(store domains.RedisStore) *GetCommand {
	return &GetCommand{
		store: store,
	}
}

func (g *GetCommand) GetName() string {
	return "GET"
}

func (g *GetCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 1 {
		return "-ERR wrong number of arguments for 'get' command\r\n"
	}
	key := cmd.Args[0]

	value, err := g.store.Get(key)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	if value == "" {
		return "$-1\r\n"
	}

	return "$" + strconv.Itoa(len(value)) + "\r\n" + value + "\r\n"
}
