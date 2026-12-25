package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type mapResult struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type mapsResponse struct {
	Count       int         `json:"count"`
	NextURL     string      `json:"next"`
	PreviousURL string      `json:"previous"`
	Results     []mapResult `json:"results"`
}

func fetchAPI(url string, cfg *config, target any) error {
	data, ok := cfg.cache.Get(url)

	if ok {
		if err := json.Unmarshal(data, target); err != nil {
			return err
		}
	} else {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("PokeAPI returned status %d", res.StatusCode)
		}

		body, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		if err := json.Unmarshal(body, target); err != nil {
			return err
		}

		cfg.cache.Add(url, body)
	}

	return nil
}

func printMaps(maps mapsResponse, cfg *config) error {
	cfg.maps.nextURL = maps.NextURL
	cfg.maps.previousURL = maps.PreviousURL

	for _, m := range maps.Results {
		fmt.Println(m.Name)
	}

	return nil
}

func commandMap(cfg *config, _ string) error {
	mapsURL := cfg.maps.nextURL
	if mapsURL == "" {
		return errors.New("No more next maps")
	}

	var maps mapsResponse

	err := fetchAPI(mapsURL, cfg, &maps)
	if err != nil {
		return err
	}

	return printMaps(maps, cfg)
}
