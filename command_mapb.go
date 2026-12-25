package main

import (
	"errors"
)

func commandMapb(cfg *config, _ string) error {
	mapsURL := cfg.maps.previousURL
	if mapsURL == "" {
		return errors.New("No more previous maps")
	}

	var maps mapsResponse

	err := fetchAPI(mapsURL, cfg, &maps)
	if err != nil {
		return err
	}

	return printMaps(maps, cfg)
}
