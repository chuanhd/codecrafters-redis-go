package application

import (
	"bufio"
	"net"

	"github.com/codecrafters-io/redis-starter-go/app/infrastructure"
)

type CommandHandler struct {
	registry *CommandRegistry
}

func NewCommandHandler(registry *CommandRegistry) *CommandHandler {
	return &CommandHandler{
		registry: registry,
	}
}

func (ch *CommandHandler) HandleCommand(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	parser := infrastructure.NewRESPCommandParser(reader)

	for {
		cmd, err := parser.ParseCommand()
		if err != nil {
			conn.Write([]byte("-Error parsing command: " + err.Error() + "\r\n"))
			continue
		}

		response := ch.registry.Execute(*cmd)
		conn.Write([]byte(response))
	}
}
