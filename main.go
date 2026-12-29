package main

func main() {
	cfg := &config{
		commands:             getCommands(),
		nextLocationsURL:     "https://pokeapi.co/api/v2/location-area",
		previousLocationsURL: "",
		pokedex:              make(map[string]Pokemon),
	}
	startRepl(cfg)
}
