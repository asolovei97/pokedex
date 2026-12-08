package main

import (
	"github.com/asolovei97/pokedexcli/internal/pokeapi"
)

type Command struct {
	name        string
	description string
	callback    func(c *Config, value string) error
}

type Config struct {
	commands         map[string]Command
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	pokedex          map[string]pokeapi.RespPokemon
}

func main() {
	config := Config{
		pokedex: map[string]pokeapi.RespPokemon{},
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
			"explore": {
				name:        "explore",
				description: "Get the pokemons in the area. E.g explore <area_name>",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Attempt to catch a pokemon. E.g catch <pokemon_name>",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspect a caught pokemon. E.g inspect <pokemon_name>",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Get the list of caught pokemons",
				callback:    commandPokedex,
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
