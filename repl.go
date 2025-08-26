package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type config struct {
	next     string
	previous string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type result struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type locationAreas struct {
	Count    int      `json:"count"`
	Next     string   `json:"next"`
	Previous string   `json:"previous"`
	Results  []result `json:"results"`
}

func cleanInput(text string) []string {
	loweredText := strings.ToLower(text)
	wordsSlice := strings.Fields(loweredText)
	return wordsSlice
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	cmd := getCommands()
	helpString := "Usage:\n"
	for _, v := range cmd {
		helpString += fmt.Sprintf("\n%s: %s", v.name, v.description)
	}
	fmt.Println(helpString)
	return nil
}

func apiCall[T any](url string, data T) (T, error) {
	res, err := http.Get(url)
	if err != nil {
		return data, err
	}
	defer res.Body.Close()
	decoder := json.NewDecoder(res.Body)
	if err = decoder.Decode(&data); err != nil {
		return data, err
	}
	return data, nil
}

func commandMap(c *config) error {
	var url string
	if c.next == "" {
		url = "https://pokeapi.co/api/v2/location-area"
	} else {
		url = c.next
	}
	var locations locationAreas
	locations, err := apiCall(url, locations)
	if err != nil {
		return err
	}
	for _, r := range locations.Results {
		fmt.Println(r.Name)
	}
	c.next = locations.Next
	c.previous = locations.Previous
	return nil
}

func commandMapB(c *config) error {
	var url string
	if c.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	} else {
		url = c.previous
	}
	var locations locationAreas
	locations, err := apiCall(url, locations)
	if err != nil {
		return err
	}
	for _, r := range locations.Results {
		fmt.Println(r.Name)
	}
	c.next = locations.Next
	c.previous = locations.Previous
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
	}
}

func startRepl() {
	cmd := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to the Pokedex!")
	c := &config{
		next:     "",
		previous: "",
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		commandName := words[0]
		command, exist := cmd[commandName]
		if exist {
			err := command.callback(c)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
