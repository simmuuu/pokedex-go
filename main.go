package main

import (
	"time"

	"github.com/simmuuu/pokedex-go/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeapiClient: pokeClient,
	}
	startREPL(cfg)
}
