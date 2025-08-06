package main

import (
	"fmt"
	"os"
	"strings"
	"github.com/cameronbarnes/pokedexcli/internal/pokeapi"
	"github.com/cameronbarnes/pokedexcli/internal/pokecache"
)

type config struct {
	index int
	cache pokecache.Cache
	arg *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func commandExit(*config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(*config) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n ")
	for key, val := range commands {
		fmt.Printf("%s: %s\n", key, val.description)
	}
	return nil
}

func commandMap(config *config) error {
	result, err := pokeapi.GetLocations(config.index, &config.cache)
	if err != nil {
		return err
	}
	config.index += 20
	for _, value := range result.GetResults() {
		fmt.Println(value.Name)
	}
	return nil
}

func commandMapb(config *config) error {
	if config.index < 40 {
		fmt.Println("You're at the beginning")
		config.index = 0
		return nil
	} else {
		config.index -= 40
	}
	result, err := pokeapi.GetLocations(config.index, &config.cache)
	if err != nil {
		return err
	}
	config.index += 20
	for _, value := range result.GetResults() {
		fmt.Println(value.Name)
	}
	return nil
}

func commandExplore(config *config) error {
	if config.arg == nil {
		fmt.Println("Must provide a location name")
		return nil
	}
	result, err := pokeapi.GetLocationInfo(*config.arg, &config.cache)
	if err != nil {
		return err
	}
	if result.GetCount() == 0 {
		fmt.Println("No Pokemon at this location")
		return nil
	}
	fmt.Println("The following pokemon can be found at this location:")
	for _, val := range result.Pokemon_encounters {
		fmt.Println(val.Pokemon.Name)
	}
	return nil
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
