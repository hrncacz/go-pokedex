package main

import (
	"fmt"
)

func commandExplore(cfg *config, area string) error {
	listOfEncounters, err := cfg.pokeapiClient.ListLocationEncounters(area)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %v...\n", area)
	for _, v := range listOfEncounters.PokemonEncounters {
		fmt.Printf(" - %s\n", v.Pokemon.Name)
	}

	return nil
}
