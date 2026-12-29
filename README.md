# pokedexcli

A command-line Pokedex REPL built in Go for the [Boot.dev "Build a Pokedex"](https://www.boot.dev/courses/build-a-pokedex) course. It uses the [PokeAPI](https://pokeapi.co/) with a small in-memory, expiring cache.

## Usage

```bash
go run .
```

### Commands

- `help` – Displays a help message
- `exit` – Exit the Pokedex
- `map` – Displays the next 20 location areas
- `mapb` – Displays the previous 20 location areas
- `explore <location-area>` – List the Pokemon found in a location area
- `catch <pokemon>` – Try to catch a Pokemon
- `inspect <pokemon>` – Inspect a Pokemon you've caught
- `pokedex` – List all caught Pokemon

## Development

```bash
go test ./...
```
