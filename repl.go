package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/hrncacz/go-pokedex/internal/pokeapi"
)

type config struct {
	pokeapiClient pokeapi.Client
	pokedex       map[string]pokeapi.Pokemon
	next          *string
	previous      *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

func cleanInput(text string) []string {
	loweredText := strings.ToLower(text)
	wordsSlice := strings.Fields(loweredText)
	return wordsSlice
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exits program",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Lists 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Lists previous 20 location areas",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Lists all pokemons found in this area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch selected pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect selected pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Lists all pokemon in pokedex",
			callback:    commandPokedex,
		},
	}
}

func startRepl(cfg *config) {
	cmd := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to the Pokedex!")
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		commandName := words[0]
		command, exist := cmd[commandName]
		if exist {
			if len(words) > 1 {
				err := command.callback(cfg, words[1])
				if err != nil {
					fmt.Println(err)
				}
			} else {
				err := command.callback(cfg, "")
				if err != nil {
					fmt.Println(err)
				}
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
