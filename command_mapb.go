package main

import "fmt"

func commandMapb(cfg *config, args ...string) error {
	if cfg.previousLocationsURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	response, err := fetchLocationAreas(cfg.previousLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = response.Next
	cfg.previousLocationsURL = response.Previous

	for _, area := range response.Results {
		fmt.Println(area.Name)
	}
	return nil
}
