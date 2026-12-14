package main

import (
	"fmt"

	"github.com/nbeese/pokedex-go/internal/pokeapi"
)

func apiCaller(url string, cfg *config) error {
	page, err := pokeapi.GetAreaList(url, &cfg.cache)
	if err != nil {
		return err
	}
	cfg.next = page.Next
	cfg.previous = page.Previous

	for _, area := range page.Results {
		fmt.Println(area.Name)
	}
	return nil
}

func commandMap(cfg *config, values ...string) error {
	if cfg.next == nil {
		fmt.Println("This is the last page.")
		return nil
	}
	return apiCaller(*cfg.next, cfg)
}

func commandMapB(cfg *config, values ...string) error {
	if cfg.previous == nil {
		fmt.Println("This is the first page.")
		return nil
	}
	return apiCaller(*cfg.previous, cfg)
}
