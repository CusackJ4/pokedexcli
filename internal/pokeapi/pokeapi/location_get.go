package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) GetLocation(locName string) (RespExploreLocation, error) {
	url := baseURL + "/location-area/" + locName

	if cached, ok := c.pokecache.Get(url); ok {
		var result RespExploreLocation
		err := json.Unmarshal(cached, &result)
		if err != nil {
			return RespExploreLocation{}, err
		}
		return result, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return RespExploreLocation{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return RespExploreLocation{},
			fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return RespExploreLocation{}, err
	}

	c.pokecache.Add(url, body)

	var result RespExploreLocation
	err = json.Unmarshal(body, &result)
	if err != nil {
		return RespExploreLocation{}, err
	}
	return result, nil
}
