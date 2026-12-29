package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/amarillaRodrigo/pokedexcli/internal/pokecache"
)

const (
	baseLocationAreaURL = "https://pokeapi.co/api/v2/location-area"
	basePokemonURL      = "https://pokeapi.co/api/v2/pokemon"
)

var pokeCache = pokecache.NewCache(5 * time.Minute)

type locationAreaResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type locationAreaDetail struct {
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

// fetchJSON checks the cache first, then makes an HTTP request on a miss.
// Only successful, decodable responses are cached.
func fetchJSON(url string, target any) error {
	if cached, ok := pokeCache.Get(url); ok {
		return json.Unmarshal(cached, target)
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return fmt.Errorf("request failed with status code %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, target); err != nil {
		return err
	}

	pokeCache.Add(url, body)
	return nil
}

func fetchLocationAreas(url string) (locationAreaResponse, error) {
	var response locationAreaResponse
	err := fetchJSON(url, &response)
	return response, err
}

func fetchLocationArea(name string) (locationAreaDetail, error) {
	var detail locationAreaDetail
	err := fetchJSON(baseLocationAreaURL+"/"+name, &detail)
	return detail, err
}

func fetchPokemon(name string) (Pokemon, error) {
	var pokemon Pokemon
	err := fetchJSON(basePokemonURL+"/"+name, &pokemon)
	return pokemon, err
}
