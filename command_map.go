package main

import "fmt"

func commandMap(cfg *config, args ...string) error {
	if cfg.nextLocationsURL == "" {
		fmt.Println("you are on the last page")
		return nil
	}

	response, err := fetchLocationAreas(cfg.nextLocationsURL)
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
