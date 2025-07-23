package commands

import (
	"strconv"

	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
)

type LPushCommand struct {
	store domains.RedisStore
}

func NewLPushCommand(store domains.RedisStore) *LPushCommand {
	return &LPushCommand{
		store: store,
	}
}

func (l *LPushCommand) GetName() string {
	return "LPUSH"
}

func (l *LPushCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 2 {
		return "-ERR wrong number of arguments for 'lpush' command\r\n"
	}
	key := cmd.Args[0]
	elements := cmd.Args[1:]

	count, err := l.store.LPush(key, elements...)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	return ":" + strconv.Itoa(count) + "\r\n"
}
