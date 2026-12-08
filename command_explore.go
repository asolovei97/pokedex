package main

import "fmt"

func commandExplore(config *Config, name string) error {
	res, err := config.pokeapiClient.Explore(name)

	if err != nil {
		return err
	}

	for _, encounter := range res.Pokemon_Encounters {
		fmt.Println(encounter.Pokemon.Name)
	}
	return nil
}
