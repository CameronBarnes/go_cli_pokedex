package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for ;; {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		strs := cleanInput(scanner.Text())
		if len(strs) == 0 {
			continue
		}
		fmt.Printf("Your command was: %s\n", strs[0])
	}
}
