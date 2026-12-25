package main

import (
	"errors"
	"fmt"
)

type pokemonsResult struct {
	Pokemon struct {
		Name string `json:"name"`
	} `json:"pokemon"`
}

type pokemonsResponse struct {
	PokemonEncounters []pokemonsResult `json:"pokemon_encounters"`
}

func commandExplore(cfg *config, area string) error {
	if area == "" {
		return errors.New("No area given")
	}
	areaURL := "https://pokeapi.co/api/v2/location-area/" + area

	var pokemons pokemonsResponse

	err := fetchAPI(areaURL, cfg, &pokemons)

	if err != nil {
		return err
	}

	for _, p := range pokemons.PokemonEncounters {
		fmt.Println(p.Pokemon.Name)
	}

	return nil
}
