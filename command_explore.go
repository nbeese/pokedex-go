package main

import (
	"fmt"
	"strings"

	"github.com/nbeese/pokedex-go/internal/pokeapi"
)

func commandExplore(cfg *config, area ...string) error {
	if len(area) == 0 {
		fmt.Printf("Please provide an area name or id\n")
		return nil
	} else if len(area) > 1 {
		return fmt.Errorf("Explore called with more than one area")
	}

	url := strings.Join([]string{"https://pokeapi.co/api/v2/location-area/", area[0]}, "")
	pokemons, err := pokeapi.GetPokemonList(url, &cfg.cache)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", area[0])
	fmt.Println("Found Pokemon:")
	for _, name := range pokemons.PokemonEncounters {
		fmt.Printf("- %s\n", name.Pokemon.Name)
	}
	return nil

}
