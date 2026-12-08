package main

import "fmt"

func commandPokedex(cfg *Config, _ string) error {

	for _, pokemon := range cfg.pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}
