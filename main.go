package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Config struct {
	Count    int    `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type cliCommand struct {
	name string
	description string
	callback func(cfg *Config) error
}



func commandExit(cfg *Config) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config) error{
	fmt.Println("Welcome to the Pokedex!\nUsage:\n\nhelp: Displays a help message\nexit: Exit the Pokedex")
	return nil
}

func commandMap(cfg *Config) error{
	var apiUrl string
	if cfg.Next != nil && *cfg.Next != ""{
		apiUrl = *cfg.Next
	} else {
		apiUrl = "https://pokeapi.co/api/v2/location-area"
	}

	res, err := http.Get(apiUrl)
	if err != nil {
    	return fmt.Errorf("error fetching data: %v", err)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	defer res.Body.Close()

	data := Config{}
	err = json.Unmarshal(body, &data)

	if err != nil {
		fmt.Errorf("Error while Unmarshaing: %v", err)
	}

	// Update the config with new pagination URLs
	cfg.Next = data.Next
	cfg.Previous = data.Previous

	for _,val := range data.Results {
		fmt.Println(val.Name)
	}

	return nil
}

func commandBMap(cfg *Config) error {
	if cfg.Previous == nil || *cfg.Previous == "" {
    	fmt.Println("No previous page available")
     	return nil
	}

	res, err := http.Get(*cfg.Previous)
	if err != nil {
		return err
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	data := Config{}
	err = json.Unmarshal(body, &data)
	if err != nil{
		return err
	}

	cfg.Previous = data.Previous
	cfg.Next = data.Next

	for _, val := range data.Results {
        fmt.Println(val.Name)
    }
    return nil
}


func main(){

	availableCommands := map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: commandHelp,
		},
		"map": {
			name: "map",
			description: "Displays the name of 20 locations",
			callback: commandMap,
		},
		"bmap": {
			name: "bmap",
			description: "Displays the names of previous 20 locations",
			callback: commandBMap,
		},
	}




	scanner := bufio.NewScanner(os.Stdin)

	cfg := &Config{}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()

		if val, ok := availableCommands[userInput] ; ok {
			val.callback(cfg)
		} else {
			fmt.Println("Unknown command")
		}
	}
}
