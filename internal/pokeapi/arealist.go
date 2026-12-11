package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/nbeese/pokedex-go/internal/pokecache"
)

func GetAreaList(url string, c *pokecache.Cache) (LocationResponse, error) {

	var locRes LocationResponse

	hit, ok := c.Get(url)
	if ok {
		err := json.Unmarshal(hit, &locRes)
		if err != nil {
			return locRes, err
		}
		return locRes, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error requesting page")
		return locRes, err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Error getting the response")
		return locRes, err
	}

	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return locRes, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading the body")
		return locRes, err
	}

	err = json.Unmarshal(body, &locRes)
	if err != nil {
		fmt.Println("Error unmarshalling the body")
		return locRes, err
	}

	c.Add(url, body)
	return locRes, nil
}
