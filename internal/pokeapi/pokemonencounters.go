package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/nbeese/pokedex-go/internal/pokecache"
)

func GetPokemonList(url string, c *pokecache.Cache) (PokemonList, error) {

	var pokemons PokemonList

	hit, ok := c.Get(url)
	if ok {
		err := json.Unmarshal(hit, &pokemons)
		if err != nil {

			return pokemons, err
		}
		return pokemons, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error requesting page")
		return pokemons, err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Error getting the response")
		return pokemons, err
	}

	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return pokemons, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading the body")
		return pokemons, err
	}

	err = json.Unmarshal(body, &pokemons)
	if err != nil {
		fmt.Println("Error unmarshalling the body")
		return pokemons, err
	}

	c.Add(url, body)
	return pokemons, nil
}
