package main

import "fmt"

func commandMap(cfg *config, arg1 string) error {
	locations, err := cfg.pokeapiClient.ListLocations(cfg.next)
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

func commandMapB(cfg *config, arg1 string) error {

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
