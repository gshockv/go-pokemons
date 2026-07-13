package service

import (
	"encoding/json"
	"net/http"

	"net.gshockv/go-pokemons/model"
)

const (
	PokeApiUrl = "https://pokeapi.co/api/v2/pokemon/"
	Pikachu    = "pikachu"
)

type pokeService struct {
}

func NewPokeService() *pokeService {
	return &pokeService{}
}

func (*pokeService) LoadPikachu() (model.Pokemon, error) {
	return NewPokeService().LoadPokemon(Pikachu)
}

func (*pokeService) LoadPokemon(pokeName string) (model.Pokemon, error) {
	resp, err := http.Get(PokeApiUrl + pokeName)
	if err != nil {
		return model.Pokemon{}, err
	}

	pokemon := model.Pokemon{}

	if err := json.NewDecoder(resp.Body).Decode(&pokemon); err != nil {
		return model.Pokemon{}, err
	}

	return pokemon, nil
}
