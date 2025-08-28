package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c Client) ListLocations(pageURL *string) (LocationArea, error) {
	locations := LocationArea{}
	url := baseurl + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}
	cachedData, exist := c.cache.Get(url)
	if exist {
		if err := json.Unmarshal(cachedData, &locations); err != nil {
			return LocationArea{}, err
		}
		return locations, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationArea{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationArea{}, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationArea{}, err
	}
	if err = json.Unmarshal(data, &locations); err != nil {
		return LocationArea{}, err
	}
	c.cache.Add(url, data)
	return locations, nil
}
