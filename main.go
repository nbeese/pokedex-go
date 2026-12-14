package main

import (
	"time"

	"github.com/nbeese/pokedex-go/internal/pokeapi"
	"github.com/nbeese/pokedex-go/internal/pokecache"
)

func main() {
	startPage := "https://pokeapi.co/api/v2/location-area/"
	cfg := &config{
		commands:     getCommands(),
		usersPokedex: map[string]pokeapi.Pokemon{},
		next:         &startPage,
		cache:        *pokecache.NewCache(5 * time.Minute),
	}
	startRepl(cfg)
}
