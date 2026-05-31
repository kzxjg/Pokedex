package main

import (
	"fmt"
)

func commandMap(cfg *config, args ...string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.Next != nil {
		url = *cfg.Next
	}

	data, err := getPokeAPI(url)
	if err != nil {
		return err
	}
	for _, result := range data.Results {
		fmt.Println(result.Name)
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous
	return nil
}
