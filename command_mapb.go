package main

import (
	"errors"
)

func commandMapb(cfg *config) error {
	mapsURL := cfg.maps.previousURL
	if mapsURL == "" {
		return errors.New("No more previous maps")
	}

	return fetchAPI(mapsURL, cfg)
}
