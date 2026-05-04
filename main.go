package main

import (
	"time"
	"github.com/SyntaxSamurai/Bootdev/Pokedex/internal/pokeapi" 
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeapiClient: pokeClient,
	}

	startRepl(cfg)
}
