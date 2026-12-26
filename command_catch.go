package main

import (
	"errors"
	"fmt"
	"math/rand"
)

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
}

func commandCatch(cfg *config, pokemonName string) error {
	if pokemonName == "" {
		return errors.New("No pokemon given")
	}
	pokemonURL := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	var pokemon Pokemon

	err := fetchAPI(pokemonURL, cfg, &pokemon)

	if err != nil {
		return err
	}

	pokemonCatched := false

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	if pokemon.BaseExperience == 0 {
		pokemonCatched = true
	} else {
		catchChance := rand.Intn(pokemon.BaseExperience)
		if catchChance < 30 {
			pokemonCatched = true
		}
	}

	if pokemonCatched {
		cfg.pokemons[pokemon.Name] = pokemon
		fmt.Printf("%s was caught!\n", pokemon.Name)
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}
