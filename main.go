package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/cameronbarnes/pokedexcli/internal/pokeapi"
	"github.com/cameronbarnes/pokedexcli/internal/pokecache"
)

var commands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
	"map": {
		name:        "map",
		description: "Get the next 20 locations in the map",
		callback:    commandMap,
	},
	"mapb": {
		name:        "mapb",
		description: "Get the previous 20 locations in the map",
		callback:    commandMapb,
	},
	"explore": {
		name:        "explore",
		description: "Explore a location by name to see what pokemon can be found there",
		callback:    commandExplore,
	},
	"catch": {
		name:        "catch",
		description: "Attempt to catch a pokemon by name",
		callback:    commandCatch,
	},
	"inspect": {
		name:        "inspect",
		description: "View the details of a pokemon you have caught",
		callback:    commandInspect,
	},
	"pokedex": {
		name:        "pokedex",
		description: "List all caught pokemon",
		callback:    commandPokedex,
	},
}

func main() {

	commands["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	}

	config := &config{}
	config.cache = pokecache.NewCache(time.Minute * 2)
	config.pokedex = map[string]pokeapi.Pokemon{}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		strs := cleanInput(scanner.Text())
		if len(strs) == 0 {
			continue
		}
		cmd, ok := commands[strs[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		if len(strs) > 1 {
			config.arg = &strs[1]
		}
		if err := cmd.callback(config); err != nil {
			fmt.Println(err)
		}
	}
}
