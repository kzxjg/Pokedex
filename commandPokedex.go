package main

import "fmt"

func printPokedex(cfg *config, args ...string) error {
	for _, name := range cfg.pokedex {
		fmt.Println(name.Name)
	}
	return nil
}
