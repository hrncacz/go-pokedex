package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func cleanInput(text string) []string {
	loweredText := strings.ToLower(text)
	wordsSlice := strings.Fields(loweredText)
	return wordsSlice
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	cmd := getCommands()
	helpString := "Usage:\n"
	for _, v := range cmd {
		helpString += fmt.Sprintf("\n%s: %s", v.name, v.description)
	}
	fmt.Println(helpString)
	return nil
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
	}
}

func startRepl() {
	cmd := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to the Pokedex!")
	for {
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		commandName := words[0]
		command, exist := cmd[commandName]
		if exist {
			err := command.callback()
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
