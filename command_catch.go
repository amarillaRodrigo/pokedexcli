package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("Please provide a Pokemon name")
		return nil
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, err := fetchPokemon(name)
	if err != nil {
		return err
	}

	// Higher base experience makes a Pokemon harder to catch.
	const catchThreshold = 50
	if rand.Intn(pokemon.BaseExperience+1) < catchThreshold {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
	return nil
}
