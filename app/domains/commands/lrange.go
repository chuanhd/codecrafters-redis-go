package commands

import (
	"strconv"

	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
)

type LRangeCommand struct {
	store domains.RedisStore
}

func NewLRangeCommand(store domains.RedisStore) *LRangeCommand {
	return &LRangeCommand{
		store: store,
	}
}

func (l *LRangeCommand) GetName() string {
	return "LRANGE"
}

func (l *LRangeCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 3 {
		return "-ERR wrong number of arguments for 'lrange' command\r\n"
	}
	key := cmd.Args[0]
	startInt, errParseStart := strconv.Atoi(cmd.Args[1])
	endInt, errParseEnd := strconv.Atoi(cmd.Args[2])
	if errParseStart != nil || errParseEnd != nil {
		return "-ERR invalid range arguments\r\n"
	}

	values, err := l.store.LRange(key, startInt, endInt)
	if err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	if len(values) == 0 {
		return "*0\r\n"
	}

	response := "*" + strconv.Itoa(len(values)) + "\r\n"
	for _, value := range values {
		response += "$" + strconv.Itoa(len(value)) + "\r\n"
		response += value + "\r\n"
	}
	return response
}
