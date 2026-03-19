package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	url := baseURL + "/location-area/"

	if pageURL != nil {
		url = *pageURL
	}

	if cached, ok := c.pokecache.Get(url); ok {
		var result RespShallowLocations
		err := json.Unmarshal(cached, &result)
		if err != nil {
			return RespShallowLocations{}, err
		}
		return result, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer res.Body.Close()
	if res.StatusCode > 299 {
		return RespShallowLocations{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	// io.Readall() returns in []byte format, which is why json.unmarshall is used.
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return RespShallowLocations{}, err
	}

	c.pokecache.Add(url, body)

	var result RespShallowLocations
	err = json.Unmarshal(body, &result)
	if err != nil {
		return RespShallowLocations{}, err
	}
	return result, nil
}
