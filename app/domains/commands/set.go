package commands

import domains "github.com/codecrafters-io/redis-starter-go/app/domains"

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

	if err := p.store.Set(key, value); err != nil {
		return "-ERR " + err.Error() + "\r\n"
	}

	// Here you would typically set the key-value pair in your data store
	return "+OK\r\n"
}
