package main

import "fmt"

func commandInspect(cfg *config, pkm ...string) error {

	if len(pkm) == 0 {
		fmt.Printf("Please provide a pokemon name or id\n")
		return nil
	} else if len(pkm) > 1 {
		return fmt.Errorf("Inspect called with more than one area")
	}
	name := pkm[0]

	_, ok := cfg.usersPokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	} else {
		fmt.Printf("Name: %v\n", cfg.usersPokedex[name].Name)
		fmt.Printf("Height: %v\n", cfg.usersPokedex[name].Height)
		fmt.Printf("Weight: %v\n", cfg.usersPokedex[name].Weight)
		fmt.Println("Stats:")
		for _, stat := range cfg.usersPokedex[name].Stats {
			fmt.Printf(" -%v: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, pktype := range cfg.usersPokedex[name].Types {
			fmt.Printf(" - %v\n", pktype.Type.Name)
		}
		return nil
	}
}
