package main

import (
	"fmt"
)

func commandMap(cfg *config, args ...string) error {

	result, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = result.Next
	cfg.previousLocationsURL = result.Previous

	for _, loc := range result.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, args ...string) error {

	if cfg.previousLocationsURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	result, err := cfg.pokeapiClient.ListLocations(cfg.previousLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = result.Next
	cfg.previousLocationsURL = result.Previous

	for _, loc := range result.Results {
		fmt.Println(loc.Name)
	}
	return nil
}
