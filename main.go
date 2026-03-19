package main

import (
	"time"

	"github.com/cusackj4/pokedexcli/internal/pokeapi/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeapiClient: pokeClient,
		caughtPokemon: make(map[string]pokeapi.RespPokemonDetails),
	}
	startRepl(cfg)
}
