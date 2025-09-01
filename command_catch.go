package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, pokemonName string) error {
	pokemon, err := cfg.pokeapiClient.Pokemon(pokemonName)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	catchTry := rand.Intn(pokemon.BaseExperience)
	if catchTry > int(pokemon.BaseExperience/2) {
		fmt.Printf("%s was caught!", pokemon.Name)
		cfg.pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}
