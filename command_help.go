package main

import "fmt"

func commandHelp(cfg *Config, _ []string) error {
	fmt.Println("Welcome to the Pokedex!")
	for _, c := range commands {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}
	return nil
}
