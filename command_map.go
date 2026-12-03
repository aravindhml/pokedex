package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMap(c *config, args ...string) error {
	var body []byte
	url := c.next
	if len(c.next) == 0 {
		url = "https://pokeapi.co/api/v2/location-area?offset=0&limit=20,"
	}
	val, found := c.cache.Get(url)
	if found {
		body = val
	} else {
		res, err := http.Get(url)
		if err != nil {
			fmt.Println("Error in retreiving data")
			return err
		}
		defer res.Body.Close()

		body, err = io.ReadAll(res.Body)
		if err != nil {
			fmt.Println("Error in parsing data")
			return err
		} else if res.StatusCode == 200 {
			c.cache.Add(url, body)
		}
	}

	// fmt.Println(string(body))
	var result location

	err := json.Unmarshal(body, &result)
	if err != nil {
		fmt.Println("Error while unmarshalling json")
	}
	c.next = result.Next
	c.previous = result.Previous

	for _, loc := range result.Results {
		fmt.Println(loc.Name)
	}

	return err
}

type location struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}
