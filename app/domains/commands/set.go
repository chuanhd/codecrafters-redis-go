package commands

import (
	"fmt"
	"strconv"
	"strings"

	domains "github.com/codecrafters-io/redis-starter-go/app/domains"
)

type SetCommand struct {
	store domains.RedisStore
}

func NewSetCommand(store domains.RedisStore) *SetCommand {
	return &SetCommand{
		store: store,
	}
}

func (p *SetCommand) GetName() string {
	return "SET"
}

func (p *SetCommand) Execute(cmd domains.Command) string {
	if len(cmd.Args) < 2 {
		return "-ERR wrong number of arguments for 'set' command\r\n"
	}
	key := cmd.Args[0]
	value := cmd.Args[1]

	// Handle optional expiry argument
	if len(cmd.Args) >= 4 && strings.ToLower(cmd.Args[2]) == "px" {
		seconds, err := strconv.Atoi(cmd.Args[3])
		if err != nil {
			return "-ERR invalid expiry value\r\n"
		}
		fmt.Printf("DEBUG: Setting key '%s' with value '%s' and expiry %d milliseconds\n", key, value, seconds)
		err = p.store.SetWithExpiry(key, value, int64(seconds))
		if err != nil {
			return "-ERR " + err.Error() + "\r\n"
		}
	} else {
		if err := p.store.Set(key, value); err != nil {
			return "-ERR " + err.Error() + "\r\n"
		}
	}

	// Here you would typically set the key-value pair in your data store
	return "+OK\r\n"
}
