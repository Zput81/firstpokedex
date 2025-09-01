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

	if val, ok := c.cache.Get(url); ok {
		locationsResp := RespShallowLocations{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return RespShallowLocations{}, err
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

	locationsResp := RespShallowLocations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, err
	}

	c.cache.Add(url, dat)
	return locationsResp, nil
}

type locationAreaList struct {
	Next     *string            `json:"next"`
	Previous *string            `json:"previous"`
	Results  []locationAreaItem `json:"results"`
}
type locationAreaItem struct {
	Name string `json:"name"`
}

func (c *Client) ListLocationAreas(url string) ([]string, *string, *string, error) {
	if url == "" {
		url = baseURL + "/location-area"
	}

	var data []byte
	if b, ok := c.cache.Get(url); ok {
		data = b
	} else {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, nil, nil, err
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, nil, nil, err
		}
		defer resp.Body.Close()

		dat, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, nil, nil, err
		}
		c.cache.Add(url, dat)
		data = dat
	}

	var list locationAreaList
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, nil, nil, err
	}

	names := make([]string, 0, len(list.Results))
	for _, it := range list.Results {
		names = append(names, it.Name)
	}
	return names, list.Next, list.Previous, nil
}
