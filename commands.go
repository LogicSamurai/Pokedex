package main

import (
	"errors"
	"fmt"
	"math/rand"
	"os"

)

func commandExit(cfg *config, params ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, params ...string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandMapf(cfg *config, params ...string) error {
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.prevLocationsURL = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, params ...string) error {
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	locationResp, err := cfg.pokeapiClient.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationResp.Next
	cfg.prevLocationsURL = locationResp.Previous

	for _, loc := range locationResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandExplore(cfg *config, params ...string) error {
	if len(params) != 1 {
		fmt.Println("Invalid area")
		return nil
	}
	area := params[0]

	if area == "" {
		fmt.Println("No area to explore")
		return nil
	}

	fmt.Println("Exploring the area...")
	resp, err := cfg.pokeapiClient.ListLocationsDetail(area)
	if err != nil {
		return err
	}

	for _, encounter := range resp.PokemonEncounters {
		name := encounter.Pokemon.Name

		fmt.Printf("%v\n", name)
	}

	return nil
}

func commandCatch(cfg *config, params ...string) error {
	if len(params) != 1 {
		fmt.Println("Invalid inputs")
		return nil
	}
	pokemon := params[0]

	if pokemon == "" {
		fmt.Println("No pokemon to catch")
		return nil
	}

	pokemonData, err := cfg.pokeapiClient.GetPokemonDetail(pokemon)

	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", pokemon)
	// Further process the data
	normalizedExperience := float32(pokemonData.BaseExperience) / 1000.0

	catchChance := 1 - normalizedExperience

	if catchChance < 0.1 {
		catchChance = 0.1
	}

	if catchChance > 0.9 {
		catchChance = 0.9
	}

	roll := rand.Float32()

	if roll < catchChance {
		fmt.Printf("%v was caught!\n", pokemon)
		cfg.pokedex[pokemon] = pokemonData
	} else {
		fmt.Printf("%v escaped!\n", pokemon)
	}

	return nil
}

func commandInspect(cfg *config, params ...string) error {
	if len(params) != 1 {
		fmt.Println("Invalid inputs")
		return nil
	}
	pokemon := params[0]

	if pokemon == "" {
		fmt.Println("No pokemon to catch")
		return nil
	}

	pokemonData, ok := cfg.pokedex[pokemon]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %v\n", pokemonData.Name)
	fmt.Printf("Height: %v\n", pokemonData.Height)
	fmt.Printf("Weight: %v\n", pokemonData.Weight)
	fmt.Println("Stats:")
	for _,v := range(pokemonData.Stats) {
		fmt.Printf(" - %v: %v\n",v.Stat.Name, v.BaseStat)
	}

	fmt.Println("Types:")
	for _, v := range pokemonData.Types {
		fmt.Printf(" - %v\n", v.Type.Name)
	}


	return nil
} 

func commandPokedex(cfg *config, params ...string) error {
	if len(cfg.pokedex) < 1 {
		fmt.Println("Your Pokedex is Empty")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for _, val := range(cfg.pokedex){
		fmt.Printf(" - %v\n",val.Name)
	}

	return nil
}
