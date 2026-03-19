package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/cusackj4/pokedexcli/internal/pokeapi/pokeapi"
)

type config struct {
	pokeapiClient        pokeapi.Client
	nextLocationsURL     *string
	previousLocationsURL *string
	caughtPokemon        map[string]pokeapi.RespPokemonDetails
}
type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Pokedex >")
	for scanner.Scan() {

		text := scanner.Text()
		textSlice := cleanInput(text) // returns a slice of words
		if len(textSlice) > 0 {
			firstWord := textSlice[0]
			commands := getCommands()
			// struct = specific struct
			entry, exists := commands[firstWord]
			if exists {
				// calls function at entry.callback (e.g. at exit.callback)
				err := entry.callback(cfg, textSlice[1:]...)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Print("Unknown Command\n")
			}
		}
		fmt.Print("Pokedex >")
	}
}

func cleanInput(text string) []string {
	words := strings.ToLower(text)
	words_slices := strings.Fields(words)

	// DEBUG CODE fmt.Printf("%q\n", words_slices)
	return words_slices
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "displays the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "displays the previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "explore an area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "view your pokedex",
			callback:    commandPokedex,
		},
	}
}
