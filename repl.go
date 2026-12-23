package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type mapURLs struct {
	nextURL     string
	previousURL string
}

type config struct {
	commands map[string]cliCommand
	maps     mapURLs
}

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
	callback    func(*config) error
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		cmdText := scanner.Text()
		cleanCmd := cleanInput(cmdText)
		if len(cleanCmd) == 0 {
			continue
		}

		cmdName := cleanCmd[0]
		command, exists := cfg.commands[cmdName]

		if !exists {
			fmt.Println("Unknown command")
		} else {
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}
