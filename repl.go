package main

import (
	"strings"
)

func cleanInput(text string) []string {
	trimmedText := strings.TrimSpace(text)

	lovercasedText := strings.ToLower(trimmedText)

	return strings.Fields(lovercasedText)
}
