package main

func main() {
	commands = map[string]cliCommand{
		"help":    {name: "help", description: "Displays a help message", callback: commandHelp},
		"exit":    {name: "exit", description: "Exit the Pokedex", callback: commandExit},
		"map":     {name: "map", description: "List location areas", callback: commandMap},
		"mapb":    {name: "mapb", description: "Lists previous 20 locations", callback: commandMapb},
		"explore": {name: "explore", description: "Explore area", callback: commandExplore},
		"catch":   {name: "catch", description: "Catches Pokemon and adds to Pokedex", callback: commandCatch},
		"inspect": {name: "inspect", description: "Inspects caught Pokemon", callback: commandInspect},
		"pokedex": {name: "pokedex", description: "Lists Pokemon currently in Pokedex", callback: commandPokedex},
	}

	cfg := newConfig()
	startRepl(cfg)
}
