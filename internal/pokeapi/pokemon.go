package pokeapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func (c Client) Pokemon(pokemonName string) (Pokemon, error) {
	pokemon := Pokemon{}
	url := fmt.Sprintf("%s/%s/%s", baseurl, "pokemon", pokemonName)
	cachedData, exist := c.cache.Get(url)
	if exist {
		if err := json.Unmarshal(cachedData, &pokemon); err != nil {
			return Pokemon{}, err
		}
		return pokemon, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Pokemon{}, errors.New(res.Status)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}
	if err = json.Unmarshal(data, &pokemon); err != nil {
		return Pokemon{}, err
	}
	c.cache.Add(url, data)
	return pokemon, nil
}
