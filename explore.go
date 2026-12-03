package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func explore(c *config, args ...string) error {
	var body []byte
	if len(args) < 1 {
		fmt.Println("Need atleast one area name as argument")
		return nil
	}
	area := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + area
	value, found := c.cache.Get(url)
	if found {
		body = value
	} else {
		res, err := http.Get(url)
		if err != nil {
			fmt.Println("error retriving locationArea")
			return err
		}

		defer res.Body.Close()
		body, err = io.ReadAll(res.Body)
		if err != nil {
			fmt.Println("error parsing locationArea")
			return err
		} else if res.StatusCode == 200 {
			c.cache.Add(url, body)
		}
	}

	var locationDetails locationArea
	err := json.Unmarshal(body, &locationDetails)
	if err != nil {
		fmt.Println("erorr unmarshaling json")
		return err
	}

	for _, enc := range locationDetails.PokemonEncounters {
		fmt.Println(enc.Pokemon.Name)
	}

	return nil
}

type locationArea struct {
	PokemonEncounters []struct {
		Pokemon Pokemon `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	Name string `json:"name"`
}
