package main

import "fmt"

func commandMap(cfg *config) error {
	locations, err := cfg.pokeapiClient.ListLocations(cfg.next)
	if err != nil {
		return err
	}
	fmt.Printf("Count: %d", locations.Count)
	for _, r := range locations.Results {
		fmt.Println(r.Name)
	}
	cfg.next = locations.Next
	cfg.previous = locations.Previous
	return nil
}

func commandMapB(cfg *config) error {
	if cfg.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	locations, err := cfg.pokeapiClient.ListLocations(cfg.previous)
	if err != nil {
		return err
	}
	for _, r := range locations.Results {
		fmt.Println(r.Name)
	}
	cfg.next = locations.Next
	cfg.previous = locations.Previous
	return nil
}
