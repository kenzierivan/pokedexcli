package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	// Check if data is in cache
	cacheData, ok := c.cache.Get(url)
	if ok {
		locationsResp := RespShallowLocations{}
		if err := json.Unmarshal(cacheData, &locationsResp); err != nil {
			return RespShallowLocations{}, nil
		}

		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShallowLocations{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShallowLocations{}, err
	}

	// Add data to cache
	c.cache.Add(url, dat)

	locationsResp := RespShallowLocations{}
	if err := json.Unmarshal(dat, &locationsResp); err != nil {
		return RespShallowLocations{}, nil
	}

	return locationsResp, nil
}