package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) GetPokemon(pokeName string) (RespPokemonDetails, error) {
	url := baseURL + "/pokemon/" + pokeName

	if cached, ok := c.pokecache.Get(url); ok {
		var result RespPokemonDetails
		err := json.Unmarshal(cached, &result)
		if err != nil {
			return RespPokemonDetails{}, err
		}
		return result, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return RespPokemonDetails{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return RespPokemonDetails{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return RespPokemonDetails{}, err
	}

	c.pokecache.Add(url, body)

	var result RespPokemonDetails
	err = json.Unmarshal(body, &result)
	if err != nil {
		return RespPokemonDetails{}, err
	}
	return result, nil

}
