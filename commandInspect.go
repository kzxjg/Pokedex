package main

import "fmt"

func inspectPokemon(cfg *config, args ...string) error {

	pokemon, ok := cfg.pokedex[args[0]]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Println("Name", pokemon.Name)
	fmt.Println("Weight", pokemon.Weight)
	fmt.Println("Stats")
	for _, stat := range pokemon.Stats {
		fmt.Println(stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types")
	for _, types := range pokemon.Types {
		fmt.Println(types.Type.Name)
	}
	return nil

}
