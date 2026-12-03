package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"pokedexcli/internal/pokecache"
)

func cleanInput(text string) []string {
	s := strings.Fields(strings.ToLower(text))
	return s
}

func startRepl(c *config) {
	c.commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "helper commands",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "map of all regions",
			callback:    commandMap,
		},
		"mapb": {
			name:        "map back",
			description: "previous map",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "explore the map",
			callback:    explore,
		},
		"catch": {
			name:        "catch",
			description: "catch a pokemon",
			callback:    catch,
		},
		"inspect": {
			name:        "inspect",
			description: "show my pokemon",
			callback:    inspect,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex>")
		scanner.Scan()
		input := scanner.Text()
		s := cleanInput(input)
		if len(s) == 0 {
			continue
		}
		command := s[0]
		args := s[1:]

		value, ok := c.commands[command]
		if !ok {
			fmt.Println("Unknown command")
		} else {
			value.callback(c, args...)
		}
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(c *config, args ...string) error
}

type config struct {
	commands   map[string]cliCommand
	next       string
	previous   string
	cache      *pokecache.Cache
	my_pokemon []string
}
