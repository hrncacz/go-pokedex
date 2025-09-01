package pokeapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func (c Client) ListLocationEncounters(area string) (LocationEncounters, error) {
	locationEncounters := LocationEncounters{}
	url := fmt.Sprintf("%s/%s/%s", baseurl, "location-area", area)
	cachedData, exist := c.cache.Get(url)
	if exist {
		if err := json.Unmarshal(cachedData, &locationEncounters); err != nil {
			return LocationEncounters{}, err
		}
		return locationEncounters, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationEncounters{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationEncounters{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return LocationEncounters{}, errors.New(res.Status)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationEncounters{}, err
	}
	if err = json.Unmarshal(data, &locationEncounters); err != nil {
		return LocationEncounters{}, err
	}
	c.cache.Add(url, data)
	return locationEncounters, nil
}
