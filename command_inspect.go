package main

import (
	"fmt"
)

func commandInspect(cfg *config, pokemonName string) error {
	pokemon, exist := cfg.pokedex[pokemonName]
	if !exist {
		fmt.Printf("You did not caught this pokemon yet!\n")
		return nil
	}
	stats := ""
	for _, s := range pokemon.Stats {
		stats += fmt.Sprintf("\n  -%s: %d", s.Stat.Name, s.BaseStat)
	}
	types := ""
	for _, t := range pokemon.Types {
		types += fmt.Sprintf("\n  - %s", t.Type.Name)
	}
	fmt.Printf(`Name: %s
Height: %d
Weight: %d
Stats:%s
Types:%s
`, pokemon.Name, pokemon.Height, pokemon.Weight, stats, types)

	return nil
}
