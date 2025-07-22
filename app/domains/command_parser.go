package domains

// CommandParser defines the contract for parsing commands
type CommandParser interface {
	ParseCommand() (*Command, error)
}
