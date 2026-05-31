package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	data := args[0]
	fmt.Printf("Throwing a Pokeball at %s...", args[0])
	pokemon, err := cfg.pokeapiClient.GetEXP(data)

	if err != nil {
		return err
	}

	exp := pokemon.BaseExperience
	roll := rand.Intn(exp)

	if roll < 50 {
		fmt.Printf("%s caught!", args[0])
		cfg.pokedex[data] = pokemon
	} else {
		fmt.Printf("%s escaped!", args[0])
	}
	return nil
}
