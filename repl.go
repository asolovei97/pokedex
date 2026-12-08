package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl(config *Config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		ok := reader.Scan()

		if !ok {
			reader.Err()
			continue
		}

		input := cleanInput(reader.Text())
		if len(input) == 0 {
			continue
		}

		command, ok := config.commands[input[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		arg := ""
		if len(input) > 1 {
			arg = input[1]
		}

		if err := command.callback(config, arg); err != nil {
			fmt.Println(err)
		}

	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}
