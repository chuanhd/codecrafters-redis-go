package domains

type Command struct {
	Name string
	Args []string
}

type CommandExecutor interface {
	Execute(cmd Command) string
	GetName() string
}
