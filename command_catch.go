package main

import (
	"fmt"
	"math/rand"
)

const catchThreshold = 40

func commandCatch(cfg *Config, value string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", value)

	pokemon, err := cfg.pokeapiClient.GetPokemon(value)
	if err != nil {
		return err
	}

	baseExperience := 0
	if pokemon.Base_Experience != nil {
		baseExperience = *pokemon.Base_Experience
	}

	chanceToCatch := rand.Intn(baseExperience + 1)
	if chanceToCatch < catchThreshold {
		fmt.Printf("%s was caught!\n", value)
		cfg.pokedex[value] = pokemon
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", value)
	}

	return nil
}
