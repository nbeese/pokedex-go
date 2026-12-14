package main

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/nbeese/pokedex-go/internal/pokeapi"
)

func commandCatch(cfg *config, pkm ...string) error {

	if len(pkm) == 0 {
		fmt.Printf("Please provide a pokemon name or id\n")
		return nil
	} else if len(pkm) > 1 {
		return fmt.Errorf("Catch called with more than one area")
	}

	url := strings.Join([]string{"https://pokeapi.co/api/v2/pokemon/", pkm[0]}, "")

	pokemon, err := pokeapi.GetPokemonInfo(url, &cfg.cache)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	// hardcoded number since magikarp's 40 is lowest and basically always a catch
	difficulty := pokemon.BaseExperience
	threshold := 50
	if difficulty <= 0 {
		return fmt.Errorf("Base experience is too small")
	}

	if rand.Intn(difficulty) < threshold {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.usersPokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
	return nil
}
