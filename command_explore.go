package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {

	if len(args) == 0 {
		return errors.New("please enter a location!")
	}
	arg := args[0]
	fmt.Printf("Exploring %s...\n", arg)

	result, err := cfg.pokeapiClient.GetLocation(arg)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon: ")
	for _, encounter := range result.PokemonEncounters {
		pkmn := encounter.Pokemon.Name
		fmt.Printf(" - %s\n", pkmn)
	}
	return nil
}
