package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func catch(c *config, args ...string) error {
	if len(args) < 1 {
		fmt.Println("Atleast one pokemon needed ")
		return nil
	}
	fmt.Printf("Throwing a Pokeball at %v...\n", args[0])
	url := "https://pokeapi.co/api/v2/pokemon/" + args[0]
	res, err := http.Get(url)
	if err != nil {
		fmt.Println("Error retreving data")
		return nil
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error parsing the data")
	}

	var poke Pokemon

	err = json.Unmarshal(body, &poke)
	if err != nil {
		fmt.Println("Error in catching pokemon")
	}
	c.my_pokemon = append(c.my_pokemon, poke.Name)
	return nil
}
