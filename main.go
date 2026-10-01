package main

import (
	"github.com/asolovei97/pokedexcli/internal/pokeapi"
)

type Command struct {
	name        string
	description string
	callback    func(*Config) error
}

type Config struct {
	commands         map[string]Command
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
}

func main() {
	config := Config{
		commands: map[string]Command{
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Get the next page of locations",
				callback:    commandMapf,
			},
			"mapb": {
				name:        "mapb",
				description: "Get the previous page of locations",
				callback:    commandMapb,
			},
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
		},
	}
	startRepl(&config)
}
