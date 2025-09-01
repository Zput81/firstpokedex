package main

import (
	"fmt"
)

func commandMap(cfg *Config, _ []string) error {
	url := cfg.Next
	names, next, prev, err := cfg.pokeapiClient.ListLocationAreas(url)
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
