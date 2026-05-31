package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/kgzjg/pokedexcli/internal/pokeapi"
)

// Config struct holds shared state
type config struct {
	Next          *string
	Previous      *string
	pokeapiClient pokeapi.Client
	pokedex       map[string]pokeapi.Pokemon
}

type location struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// Get the pokeapp api
func getPokeAPI(url string) (location, error) {
	res, err := http.Get(url)

	if err != nil {
		return location{}, err
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)

	if err != nil {
		return location{}, err
	}

	var data location

	err = json.Unmarshal(body, &data)
	if err != nil {
		return location{}, err
	}

	return data, nil

}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	string_list := []string{}
	for _, s := range strings.Split(text, " ") {
		if s != "" {
			string_list = append(string_list, s)
		}
	}
	return string_list
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display help information",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the next 20 location areas",
			callback:    commandMap,
		},
		"explore": {
			name:        "explore <location_name>",
			description: "Explore a location",
			callback:    explore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Print pokemon name, type, weight, stats",
			callback:    inspectPokemon,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Print all pokemon caught",
			callback:    printPokedex,
		},
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cfg := config{
		Next:          nil,
		Previous:      nil,
		pokeapiClient: *pokeapi.NewClient(5*time.Second, 5*time.Minute),
		pokedex:       make(map[string]pokeapi.Pokemon),
	}

	commands := getCommands()
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error readint the input")
			}
			break
		}
		input := scanner.Text()
		cleaned_input := cleanInput(input)
		if len(cleaned_input) == 0 {
			continue
		}
		commandName := cleaned_input[0]
		args := cleaned_input[1:]
		command, exists := commands[commandName]
		if exists {
			err := command.callback(&cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
