package main

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

type Config struct {
	commands map[string]cliCommand
}

func main() {
	config := Config{
		commands: map[string]cliCommand{
			"exit": {name: "exit", description: "Exit the Pokedex", callback: commandExit},
			"help": {name: "help", description: "Displays a help message", callback: commandHelp},
		},
	}
	startRepl(&config)
}
