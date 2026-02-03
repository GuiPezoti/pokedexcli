package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(args) != 0 {
		return errors.New("pokedex don't need any arguments")
	}
	fmt.Println("Your Pokedex:")
	for _, value := range cfg.caughtPokemon{
		fmt.Printf("  - %s\n", value.Name)
	}
	return nil
}