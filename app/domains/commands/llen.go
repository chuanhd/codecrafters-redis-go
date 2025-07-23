package commands

import (
	"strconv"

	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
)

type LLenCommand struct {
	store domains.RedisStore
}

func NewLLenCommand(store domains.RedisStore) *LLenCommand {
	return &LLenCommand{
		store: store,
	}
}

func (l *LLenCommand) GetName() string {
	return "LLEN"
}

func (l *LLenCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) != 1 {
		return "-ERR wrong number of arguments for 'llen' command\r\n"
	}
	key := cmd.Args[0]

	length, err := l.store.LLen(key)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	return ":" + strconv.Itoa(length) + "\r\n"
}
