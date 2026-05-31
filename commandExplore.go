package main

import (
	"fmt"
)

func explore(cfg *config, args ...string) error {
	areaName := args[0]
	fmt.Printf("Exploring %s...\n", areaName)
	area, err := cfg.pokeapiClient.GetLocationArea(areaName)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, encounter := range area.PokemonEncounters {
		fmt.Println(" - " + encounter.Pokemon.Name)
	}
	return nil
}
