package main

import (
	"go-pokedex/internal/pokeapi"
	"time"
)

func main() {
	pokeclient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeapiClient: pokeclient,
	}
	startRepl(cfg)
}
