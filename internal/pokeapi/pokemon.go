package pokeapi

import "github.com/cameronbarnes/pokedexcli/internal/pokecache"

type TypeVal struct {
	Name string
	URL  string
}

type TypeSlot struct {
	Type TypeVal
}

func (t *TypeSlot) Name() string {
	return t.Type.Name
}

type StatLabel struct {
	Name string
	URL  string
}

type Stat struct {
	Base_Stat int
	Effort    int
	Stat      StatLabel
}

func (s *Stat) Name() string {
	return s.Stat.Name
}

type Pokemon struct {
	Name            string
	ID              int
	Base_Experience int
	Height          int
	Weight          int
	Stats           []Stat
	Types           []TypeSlot
}

func GetPokemon(name string, cache *pokecache.Cache) (*Pokemon, error) {
	return make_api_call_single[Pokemon]("pokemon", name, cache)
}
