package main

import "fmt"

func commmandInspect(cfg *config, args []string) error {
	pokemon := args[0]
	if len(pokemon) < 1 {
		fmt.Println("usage: inspect <Pokemon>\n")
		return nil
	}

	pokemonDetails, ok := cfg.pokedex[pokemon]
	if !ok {
		fmt.Println("Pokemon not in pokedex\n")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemonDetails.Name)
	fmt.Printf("Height: %v\n", pokemonDetails.Height)
	fmt.Printf("Weight: %v\n", pokemonDetails.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemonDetails.Stats {
		fmt.Printf("-%v: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, val := range pokemonDetails.Types {
		fmt.Printf("- %v\n", val.Type.Name)
	}

	return nil
}
