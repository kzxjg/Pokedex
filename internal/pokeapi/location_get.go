package pokeapi

import (
	"encoding/json"
	"io"
)

type LocationArea struct {
	Name              string `json:"name"`
	URL               string `json:"url"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (c *Client) GetLocationArea(name string) (LocationArea, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + name
	//check cache for url
	var area LocationArea
	if val, ok := c.cache.Get(url); ok {
		err := json.Unmarshal(val, &area)
		if err != nil {
			return LocationArea{}, err
		}
	} else {
		res, err := c.httpClient.Get(url)
		if err != nil {
			return LocationArea{}, err
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			return LocationArea{}, err
		}
		c.cache.Add(url, data)
		err = json.Unmarshal(data, &area)
		if err != nil {
			return LocationArea{}, err
		}
	}
	return area, nil

}
