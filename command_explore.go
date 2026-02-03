package main

import "fmt"

func commandExplore(cfg *config, args ...string) error {
	area := args[0]
	fmt.Printf("Exploring %s...\n", area)
	encountersResp, err := cfg.pokeapiClient.ExploreLocation(area)
	if err != nil {
		return err
	}

	for _, p := range encountersResp.PokmonEncounters {
		fmt.Printf(" - %s\n", p.Pokemon.Name)
	}

	return nil
}
