package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("please enter a pokemon!")
	}
	arg := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", arg)

	result, err := cfg.pokeapiClient.GetPokemon(arg)
	if err != nil {
		return err
	}

	pokeExperience := float64(result.BaseExperience)

	//challenge value decreases as pokeExperience increases
	const lambdaModifier = -0.002
	// math.EXP(x) = computes Euler's number ** X
	decay := math.Exp(lambdaModifier * pokeExperience)
	initialProb := 45.0
	challengeValue := decay * initialProb

	catchStrength := float64(rand.Intn(100))

	if catchStrength < challengeValue {
		fmt.Printf("%s was caught!\n", arg)
		cfg.caughtPokemon[result.Name] = result
	} else {
		fmt.Printf("%s escaped!\n", arg)
	}

	return nil
}
