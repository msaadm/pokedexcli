package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func commandMapb(cfg *config) error {
	mapsURL := cfg.maps.previousURL
	if mapsURL == "" {
		return errors.New("No more previous maps")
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
