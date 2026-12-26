package main

import (
	"errors"
	"fmt"
	"math/rand"
)

type PokemonResponse struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

type pokemonStat struct {
	Name     string
	BaseStat int
}

type Pokemon struct {
	Name           string
	BaseExperience int
	Height         int
	Weight         int
	Stats          []pokemonStat
	Types          []string
}

func commandCatch(cfg *config, pokemonName string) error {
	if pokemonName == "" {
		return errors.New("No pokemon given")
	}
	pokemonURL := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	var pokemonResponse PokemonResponse

	err := fetchAPI(pokemonURL, cfg, &pokemonResponse)

	if err != nil {
		return err
	}

	pokemonCatched := false

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonResponse.Name)

	if pokemonResponse.BaseExperience == 0 {
		pokemonCatched = true
	} else {
		catchChance := rand.Intn(pokemonResponse.BaseExperience)
		if catchChance < 30 {
			pokemonCatched = true
		}
	}

	if pokemonCatched {
		pokemon := pokemonResponse.toPokemon()
		cfg.pokemons[pokemon.Name] = pokemon
		fmt.Printf("%s was caught!\n", pokemon.Name)
	} else {
		fmt.Printf("%s escaped!\n", pokemonResponse.Name)
	}

	return nil
}

func (p PokemonResponse) toPokemon() Pokemon {
	var pokemon Pokemon
	pokemon.Name = p.Name
	pokemon.BaseExperience = p.BaseExperience
	pokemon.Height = p.Height
	pokemon.Weight = p.Weight

	for _, s := range p.Stats {
		pokemon.Stats = append(pokemon.Stats, pokemonStat{
			Name:     s.Stat.Name,
			BaseStat: s.BaseStat,
		})
	}

	for _, t := range p.Types {
		pokemon.Types = append(pokemon.Types, t.Type.Name)
	}

	return pokemon
}
