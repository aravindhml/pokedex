package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMapBack(c *config, args ...string) error {
	var body []byte
	url := c.previous
	if len(c.previous) == 0 {
		fmt.Println("you're on the first page")
		return nil
	}
	value, found := c.cache.Get(url)
	if found {
		body = value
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
