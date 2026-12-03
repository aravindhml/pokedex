package main

import (
	"time"

	"pokedexcli/internal/pokecache"
)

func main() {
	cache := &pokecache.Cache{}
	cache.NewCache(5 * time.Minute)
	c := &config{
		cache: cache,
	}
	startRepl(c)
}
