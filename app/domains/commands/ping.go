package commands

import domains "github.com/codecrafters-io/redis-starter-go/app/domains"

type PingCommand struct{}

func (p *PingCommand) Execute(cmd domains.Command) string {
	return "+PONG\r\n"
}

func (p *PingCommand) GetName() string {
	return "PING"
}
