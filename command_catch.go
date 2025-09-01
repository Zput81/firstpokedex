package main

import (
	"errors"
	"fmt"
	"strings"
)

func commandCatch(cfg *Config, args []string) error {

	if len(args) != 1 {
		return errors.New("you must provide a Pokemon name")
	}

	name := strings.ToLower(args[0])
	p, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	base := 75
	penalty := p.BaseExperience / 4
	chance := base - penalty
	if chance < 15 {
		chance = 15
	}
	if chance > 90 {
		chance = 90
	}
	r := cfg.rng.Intn(100)
	caught := r < chance

	if caught {
		cfg.pokedex[name] = p
		fmt.Printf("%s was caught!\n", name)
		fmt.Printf("You may now inspect with the inspect command\n")
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}
