package main

import (
	"fmt"
)

func commandMapb(cfg *Config, _ []string) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	names, next, prev, err := cfg.pokeapiClient.ListLocationAreas(cfg.Previous)
	if err != nil {
		return err
	}

	for _, n := range names {
		fmt.Println(n)
	}

	if next != nil {
		cfg.Next = *next
	} else {
		cfg.Next = ""
	}
	if prev != nil {
		cfg.Previous = *prev
	} else {
		cfg.Previous = ""
	}

	return nil
}
