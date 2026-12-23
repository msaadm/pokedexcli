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

func commandMap(cfg *config) error {
	mapsURL := cfg.maps.nextURL
	if mapsURL == "" {
		return errors.New("No more next maps")
	}

	res, err := http.Get(mapsURL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var maps mapsResponse

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, &maps); err != nil {
		return err
	}

	cfg.maps.nextURL = maps.NextURL
	cfg.maps.previousURL = maps.PreviousURL

	for _, m := range maps.Results {
		fmt.Println(m.Name)
	}

	return nil
}
