package commands

import domains "github.com/codecrafters-io/redis-starter-go/app/domains"

type EchoCommand struct{}

func (p *EchoCommand) Execute(cmd domains.Command) string {
	return "+" + cmd.Args[0] + "\r\n"
}

func (p *EchoCommand) GetName() string {
	return "ECHO"
}
