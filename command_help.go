package main

import "fmt"

func commandHelp(c *config) error {
	cmd := getCommands()
	helpString := "Usage:\n"
	for _, v := range cmd {
		helpString += fmt.Sprintf("\n%s: %s", v.name, v.description)
	}
	fmt.Println(helpString)
	return nil
}
