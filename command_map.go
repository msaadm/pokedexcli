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

func fetchAPI(mapsURL string, cfg *config) error {
	data, ok := cfg.cache.Get(mapsURL)
	var maps mapsResponse

	if ok {
		if err := json.Unmarshal(data, &maps); err != nil {
			return err
		}
	} else {
		res, err := http.Get(mapsURL)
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

		if err := json.Unmarshal(body, &maps); err != nil {
			return err
		}

		cfg.cache.Add(mapsURL, body)
	}

	cfg.maps.nextURL = maps.NextURL
	cfg.maps.previousURL = maps.PreviousURL

	for _, m := range maps.Results {
		fmt.Println(m.Name)
	}

	return nil
}

func commandMap(cfg *config) error {
	mapsURL := cfg.maps.nextURL
	if mapsURL == "" {
		return errors.New("No more next maps")
	}

	return fetchAPI(mapsURL, cfg)
}
