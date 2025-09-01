package main

import (
	"fmt"
)

func commandPokedex(cfg *config, arg1 string) error {
	fmt.Println("Your pokedex:")
	for k, _ := range cfg.pokedex {
		fmt.Printf(" - %s\n", k)
	}
	return nil
}
