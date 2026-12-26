package main

import (
	"time"

	"github.com/msaadm/pokedexcli/internal/pokecache"
)

func main() {
	cfg := config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Displays the next 20 locations",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the previous 20 locations",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Displays the area pokemons",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Try to catch the pokemon",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspect the pokemon",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "List all caught pokemons",
				callback:    commandPokedex,
			},
		},
		maps: mapURLs{
			nextURL:     "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
			previousURL: "",
		},
		cache:    pokecache.NewCache(5 * time.Minute),
		pokemons: map[string]Pokemon{},
	}
	startRepl(&cfg)
}
