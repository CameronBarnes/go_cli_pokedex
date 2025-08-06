package pokeapi

import "github.com/cameronbarnes/pokedexcli/internal/pokecache"

type Pokemon struct {
	Name string
	ID int
	Base_Experience int
	Height int
	Weight int
}

func GetPokemon(name string, cache *pokecache.Cache) (*Pokemon, error) {
	return make_api_call_single[Pokemon]("pokemon", name, cache)
}
