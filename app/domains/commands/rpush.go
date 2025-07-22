package commands

import (
	"strconv"

	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
)

type RPushCommand struct {
	store domains.RedisStore
}

func NewRPushCommand(store domains.RedisStore) *RPushCommand {
	return &RPushCommand{
		store: store,
	}
}

func (r *RPushCommand) GetName() string {
	return "RPUSH"
}

func (r *RPushCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 2 {
		return "-ERR wrong number of arguments for 'rpush' command\r\n"
	}
	key := cmd.Args[0]
	elements := cmd.Args[1:]

	count, err := r.store.RPush(key, elements...)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	return ":" + strconv.Itoa(count) + "\r\n"
}
