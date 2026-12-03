package main

import "fmt"

func inspect(c *config, args ...string) error {
	fmt.Println("Showing data from pokedex")

	for _, v := range c.my_pokemon {
		fmt.Println(v)
	}
	return nil
}
