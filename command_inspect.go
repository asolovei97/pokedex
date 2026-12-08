package main

import "fmt"

func commandInspect(cfg *Config, value string) error {
	pokemon, ok := cfg.pokedex[value]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	height := 0
	if pokemon.Height != nil {
		height = *pokemon.Height
	}
	weight := 0
	if pokemon.Weight != nil {
		weight = *pokemon.Weight
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", height)
	fmt.Printf("Weight: %d\n", weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.Base_Stat)
	}

	fmt.Println("Types:")
	for _, pokemonType := range pokemon.Types {
		fmt.Printf("  - %s\n", pokemonType.Type.Name)
	}

	return nil
}
