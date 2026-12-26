package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, _ string) error {
	if len(cfg.pokemons) == 0 {
		return errors.New("No pokemon caught yet")
	}

	fmt.Println("Your Pokedex:")
	for _, p := range cfg.pokemons {
		fmt.Printf("  - %s\n", p.Name)
	}

	return nil
}
