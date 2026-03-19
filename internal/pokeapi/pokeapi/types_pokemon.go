package pokeapi

import "fmt"

type RespPokemonDetails struct {
	BaseExperience int    `json:"base_experience"`
	Name           string `json:"name"`
	Height         int    `json:"height"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Weight int `json:"weight"`
	Types  []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

func (r RespPokemonDetails) PrintSummary() {
	fmt.Printf("Name: %s\n Height: %d\n Weight: %d\n",
		r.Name, r.Height, r.Weight)

	fmt.Println("Stats:")
	for _, stat := range r.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, pokeType := range r.Types {
		fmt.Printf("  - %s\n", pokeType.Type.Name)
	}
}
