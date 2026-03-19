package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("please enter a pokemon!")
	}
	arg := args[0]

	pokemon, caught := cfg.caughtPokemon[arg]
	if caught {
		// fmt.Printf("%s weighs %d\n", pokemon.Name, pokemon.Weight)
		pokemon.PrintSummary()
	} else {
		fmt.Printf("%s not found in collection!\n", arg)
	}

	return nil
}
