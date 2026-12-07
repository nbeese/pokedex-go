package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func getCommands() map[string]cliCommand{
	 return map[string]cliCommand{
		"help": {
				name: "help",
				description: "Displays a help message",
				callback: commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},

	}
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	str := strings.Fields(lowered)
	return str
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		commands := getCommands()
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		first := cleanInput(input)[0]
		if in, exists := commands[first]; exists {
			err := in.callback()
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
