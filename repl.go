package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/cameronbarnes/pokedexcli/internal/pokeapi"
	"github.com/cameronbarnes/pokedexcli/internal/pokecache"
)

type config struct {
	index   int
	cache   pokecache.Cache
	arg     *string
	pokedex map[string]pokeapi.Pokemon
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

func commandCatch(config *config) error {
	if config.arg == nil {
		fmt.Println("Must provide a pokemon name")
		return nil
	}
	if _, ok := config.pokedex[*config.arg]; ok {
		fmt.Println("You already have that pokemon")
		return nil
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", *config.arg)
	result, err := pokeapi.GetPokemon(*config.arg, &config.cache)
	if err != nil {
		return err
	}
	maxBaseExp := float64(635)
	halfMax := maxBaseExp / 2.0
	var bonusDifficulty int
	if result.Base_Experience < int(halfMax) {
		mult := float64(result.Base_Experience) / halfMax
		bonusDifficulty = int(20.0 * mult)
	} else {
		baseMinusHalf := float64(result.Base_Experience) - halfMax
		mult := baseMinusHalf / halfMax
		bonusDifficulty = int(20.0 + 40.0*mult)
	}
	difficulty := bonusDifficulty + 30
	rngNum := rand.Intn(100)
	success := rngNum > difficulty
	if success {
		fmt.Printf("%s was caught!\n", *config.arg)
		config.pokedex[*config.arg] = *result
	} else {
		fmt.Printf("%s escaped !\n", *config.arg)
	}
	return nil
}

func commandInspect(config *config) error {
	if config.arg == nil {
		fmt.Println("Must provide a pokemon name")
		return nil
	}
	val, ok := config.pokedex[*config.arg]
	if !ok {
		fmt.Println("You havent discoverd that pokemon yet")
		return nil
	}
	fmt.Printf("Name: %s\nHeight: %v\nWeight: %v\nStats:\n", val.Name, val.Height, val.Weight)
	for _, stat := range val.Stats {
		fmt.Printf("  -%s: %v\n", stat.Name(), stat.Base_Stat)
	}
	fmt.Println("Types:")
	for _, t := range val.Types {
		fmt.Printf("  - %s\n", t.Name())
	}
	return nil

}

func commandPokedex(config *config) error {
	fmt.Println("Your Pokedex:")
	if len(config.pokedex) == 0 {
		fmt.Println("You havent caught any pokemon yet")
	}
	for key, _ := range config.pokedex {
		fmt.Println(" -", key)
	}
	return nil
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
