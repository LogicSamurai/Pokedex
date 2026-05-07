package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// ListLocations -
func (c *Client) ListLocations(pageURL *string) (LocationAreaResponse, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	if cachedData, ok := c.cache.Get(url); ok {
		var locationsResp LocationAreaResponse
		err := json.Unmarshal(cachedData, &locationsResp)

		if err == nil {
			return locationsResp, nil
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	c.cache.Add(url,data)

	locationsResp := LocationAreaResponse{}
	err = json.Unmarshal(data, &locationsResp)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	return locationsResp, nil
}


func (c *Client) ListLocationsDetail(locationName string) (LocationAreaResponseDetailed, error) {
	url := baseURL + "/location-area/" + locationName
	if locationName == "" {
		return LocationAreaResponseDetailed{}, nil
	}

	if cachedData, ok := c.cache.Get(url); ok {
		var locationsRespDetailed LocationAreaResponseDetailed
		err := json.Unmarshal(cachedData, &locationsRespDetailed)

		if err == nil {
			return locationsRespDetailed, nil
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaResponseDetailed{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaResponseDetailed{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreaResponseDetailed{}, err
	}

	c.cache.Add(url,data)

	locationsRespDetailed := LocationAreaResponseDetailed{}
	err = json.Unmarshal(data, &locationsRespDetailed)
	if err != nil {
		return LocationAreaResponseDetailed{}, err
	}

	return locationsRespDetailed, nil
}