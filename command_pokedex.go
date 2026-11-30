package main

import "fmt"

func commandPokedex(cfg *config, _ []string) error {
	if len(cfg.pokedex) < 1 {
		fmt.Println("No pokemon in Pokedex")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.pokedex {
		fmt.Printf("- %s\n", pokemon.Name)
	}

	return nil
}
