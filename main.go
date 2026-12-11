package main

import (
	"time"

	"github.com/nbeese/pokedex-go/internal/pokecache"
)

//import (
//	"fmt"
//	)

func main() {
	startPage := "https://pokeapi.co/api/v2/location-area/"
	cfg := &config{
		commands: getCommands(),
		next:     &startPage,
		cache:    *pokecache.NewCache(5 * time.Minute),
	}
	startRepl(cfg)
}
