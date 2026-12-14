package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/nbeese/pokedex-go/internal/pokecache"
)

func GetPokemonInfo(url string, c *pokecache.Cache) (Pokemon, error) {

	var pokemon Pokemon

	hit, ok := c.Get(url)
	if ok {
		err := json.Unmarshal(hit, &pokemon)
		if err != nil {
			return pokemon, err
		}
		return pokemon, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error requesting page")
		return pokemon, err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Error getting the response")
		return pokemon, err
	}

	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return pokemon, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading the body")
		return pokemon, err
	}

	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		fmt.Println("Error unmarshalling the body")
		return pokemon, err
	}

	c.Add(url, body)
	return pokemon, nil
}
