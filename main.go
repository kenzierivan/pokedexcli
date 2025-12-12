package main

import (
	"time"
	"github.com/kenzierivan/pokedexcli/internal/pokeapi"
)

func main() {
	timeout, cacheInterval := 5 * time.Second, 5 * time.Second
	pokeClient := pokeapi.NewClient(timeout, cacheInterval)
	cfg := &config{
		pokeapiClient: pokeClient,
	}
	startRepl(cfg)
}

