package main

import (
	"fmt"
	"sort"
)

func commandPokedex(cfg *Config, _ []string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("No Pokemon entries yet")
		return nil
	}

	names := make([]string, 0, len(cfg.pokedex))
	for name := range cfg.pokedex {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Println("Your Pokedex:")
	for _, n := range names {
		fmt.Printf(" -%s\n", n)
	}
	return nil
}
