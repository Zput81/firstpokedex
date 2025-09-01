package main

import (
	"fmt"
	"strings"
)

func commandInspect(cfg *Config, args []string) error {
	if len(args) != 1 {
		fmt.Println("usage: inspect <pokemon>")
		return nil
	}
	name := strings.ToLower(args[0])

	p, ok := cfg.pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)
	fmt.Println("Stats:")
	for _, s := range p.Stats {
		fmt.Printf(" - %s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf(" - %s\n", t.Type.Name)
	}
	return nil
}
