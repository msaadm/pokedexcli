package main

import (
	"strings"
	"bufio"
	"os"
	"fmt"
)

func cleanInput(text string) []string {

	toLower := strings.ToLower(text)

	splitted := strings.Split(toLower, " ")

	var result []string

	for _, v := range splitted {
		if v != "" {
			result = append(result, v)
		}
	}

	return result
}

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var commands map[string]cliCommand

func init() {
    commands = map[string]cliCommand{
        "exit": {
            name:        "exit",
            description: "Exit the Pokedex",
            callback:    commandExit,
    },
    "help": {
            name:        "help",
            description: "Displays a help message",
            callback:    commandHelp,
        },
    }
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		cmdText := scanner.Text()
		cleanCmd := cleanInput(cmdText)
		cmdName := cleanCmd[0]

		command, exists := commands[cmdName]

		if !exists {
			fmt.Println("Unknown command")
		} else {
			err := command.callback()
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}