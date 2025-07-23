package main

import (
	"fmt"
	"net"
	"os"

	"github.com/codecrafters-io/redis-starter-go/app/application"
	"github.com/codecrafters-io/redis-starter-go/app/domains/commands"
	"github.com/codecrafters-io/redis-starter-go/app/infrastructure"
)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	defer l.Close()
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			continue
		}

		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	cmdRegistry := application.NewCommandRegistry()
	cmdHandler := application.NewCommandHandler(cmdRegistry)
	redisStore := infrastructure.NewInMemoryStore()

	// Register the PING command executor
	pingExecutor := &commands.PingCommand{}
	cmdRegistry.Register(pingExecutor)

	// Register the ECHO command executor
	echoExecutor := &commands.EchoCommand{}
	cmdRegistry.Register(echoExecutor)

	// Register the SET command executor
	setExecutor := commands.NewSetCommand(redisStore)
	cmdRegistry.Register(setExecutor)

	// Register the GET command executor
	getExecutor := commands.NewGetCommand(redisStore)
	cmdRegistry.Register(getExecutor)

	// Register the LPUSH command executor
	lpushExecutor := commands.NewLPushCommand(redisStore)
	cmdRegistry.Register(lpushExecutor)

	// Register the RPUSH command executor
	rpushExecutor := commands.NewRPushCommand(redisStore)
	cmdRegistry.Register(rpushExecutor)

	// Register the LRANGE command executor
	lrangeExecutor := commands.NewLRangeCommand(redisStore)
	cmdRegistry.Register(lrangeExecutor)

	// Register the LLEN command executor
	llenExecutor := commands.NewLLenCommand(redisStore)
	cmdRegistry.Register(llenExecutor)

	// Register the LPOP command executor
	lpopExecutor := commands.NewLPopCommand(redisStore)
	cmdRegistry.Register(lpopExecutor)

	cmdHandler.HandleCommand(conn)
	fmt.Println("Client disconnected")
}
