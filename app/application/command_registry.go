package application

import domains "github.com/codecrafters-io/redis-starter-go/app/domains"

// CommandRegistry manages all available command executors
type CommandRegistry struct {
	executors map[string]domains.CommandExecutor
}

func NewCommandRegistry() *CommandRegistry {
	return &CommandRegistry{
		executors: make(map[string]domains.CommandExecutor),
	}
}

func (cr *CommandRegistry) Register(executor domains.CommandExecutor) {
	name := executor.GetName()
	if _, exists := cr.executors[name]; exists {
		panic("Command already registered: " + name)
	}
	cr.executors[name] = executor
}

func (cr *CommandRegistry) Execute(cmd domains.Command) string {
	executor, exists := cr.executors[cmd.Name]
	if !exists {
		return "-Error unknown command: '" + cmd.Name + "'\r\n"
	}
	return executor.Execute(cmd)
}
