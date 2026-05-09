package main

import (
	"time"

	"github.com/SyntaxSamurai/Bootdev/Pokedex/internal/pokeapi"
	"github.com/SyntaxSamurai/Bootdev/Pokedex/internal/pokecache"
)

func main() {
	cache := pokecache.NewCache(5 * time.Minute)
	pokeClient := pokeapi.NewClient(5 * time.Second, cache)
	pokedex := make(map[string]pokeapi.Pokemon)
	cfg := &config{
		pokeapiClient: pokeClient,
		pokedex: pokedex,
	}

	startRepl(cfg)
}
