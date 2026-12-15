package main

import "fmt"

func commandPokedex(cfg *config, values ...string) error {

	if len(cfg.usersPokedex) == 0 {
		fmt.Println("No pokemon caught yet")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for pkm := range cfg.usersPokedex {
		fmt.Printf(" - %v\n", cfg.usersPokedex[pkm].Name)
	}
	return nil
}
