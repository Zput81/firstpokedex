package main

import (
	"bufio"
	"firstpokedex/internal/pokeapi"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, []string) error
}

var commands map[string]cliCommand

func startRepl(cfg *Config) {
	reader := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}
		args := words[1:]
		commandName := words[0]
		cmd, ok := commands[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		if err := cmd.callback(cfg, args); err != nil {
			fmt.Println(err)
		}

	}
}

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	return strings.Fields(lower)
}

type Config struct {
	Next          string
	Previous      string
	pokeapiClient pokeapi.Client
	pokedex       map[string]pokeapi.Pokemon
	rng           *rand.Rand
}

func newConfig() *Config {
	apiClient := pokeapi.NewClient(10*time.Second, 5*time.Minute)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	return &Config{
		Next:          "",
		Previous:      "",
		pokeapiClient: apiClient,
		pokedex:       make(map[string]pokeapi.Pokemon),
		rng:           rng,
	}
}
