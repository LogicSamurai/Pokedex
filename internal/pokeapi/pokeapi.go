package pokeapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const (
	baseURL = "https://pokeapi.co/api/v2"
)

func (c *Client) GetPokemonDetail(pokemonName string) (Pokemon, error) {
	url := baseURL + "/pokemon/"

	if pokemonName == ""{
		return Pokemon{}, errors.New("Please give correct pokemon name.")
	}

	url = url + pokemonName

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, err
	}

	pokemonData := Pokemon{}
	err = json.Unmarshal(data, &pokemonData)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemonData, nil
}
