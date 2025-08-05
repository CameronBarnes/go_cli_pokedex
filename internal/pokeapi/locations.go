package pokeapi

import (
	"errors"
	"fmt"
	"github.com/cameronbarnes/pokedexcli/internal/pokecache"
)

type Location struct {
	Name string
	Url  string
}

type LocationResponse struct {
	Count    int 
	Next     *string
	Previous *string
	Results  []Location
}

func (l *LocationResponse) GetCount() int {
	return l.Count
}

func (l *LocationResponse) GetNext() *string {
	return l.Next
}

func (l *LocationResponse) GetPrevious() *string {
	return l.Previous
}

func (l *LocationResponse) GetResults() []Location {
	return l.Results
}

func GetLocations(index int, cache *pokecache.Cache) (*LocationResponse, error) {
	query := fmt.Sprintf("?limit=20&offset=%v", index)
	val, err := make_api_call[Location, *LocationResponse]("location-area", query, cache)
	if val == nil {
		if err == nil {
			return nil, errors.New("Response and error are both nil!")
		}
		return nil, err
	}
	return *val, err
}
