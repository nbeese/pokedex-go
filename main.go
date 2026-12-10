package main

//import (
//	"fmt"
//	)

func main() {
	startPage := "https://pokeapi.co/api/v2/location-area/"
	cfg := &config{
		commands: getCommands(),
		next:     &startPage,
	}
	startRepl(cfg)
}
