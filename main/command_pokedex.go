package main

import "fmt"

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.caughtPokemon) == 0 {
		fmt.Println("Your Pokedex is empty.")
	} else {
		fmt.Println("Your Pokedex:")
		for _, p := range cfg.caughtPokemon {
			fmt.Printf(" - %s\n", p.Name)
		}
	}
	return nil
}
