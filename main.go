package main

import (
	"time"

	"github.com/hrncacz/go-pokedex/internal/pokeapi"
)

func main() {
	pokeclient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeapiClient: pokeclient,
		pokedex:       map[string]pokeapi.Pokemon{},
	}
	startRepl(cfg)
}
