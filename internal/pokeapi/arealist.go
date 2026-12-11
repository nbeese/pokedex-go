package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GetAreaList(url string) (LocationResponse, error) {
	var locRes LocationResponse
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
	return locRes, nil
}
