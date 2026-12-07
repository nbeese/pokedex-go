package main

import (
	"strings"
)

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	str := strings.Fields(lowered)
	return str
}
