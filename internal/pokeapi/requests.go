package pokeapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"io"
	"fmt"
	"github.com/cameronbarnes/pokedexcli/internal/pokecache"
)

func make_get_request(baseURL, path string, cache *pokecache.Cache) (body []byte, error error) {
	fullURL := baseURL + path
	if val, ok := cache.Get(fullURL); ok {
		return val, nil
	}
	resp, err := http.Get(fullURL)
	if err != nil {
		return []byte{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		fmt.Println(resp.Status)
		return []byte{}, errors.New("Non-OK status code")
	}
	body, err_2 := io.ReadAll(resp.Body)
	if err_2 != nil {
		return []byte{}, err_2
	}
	cache.Add(fullURL, body)
	return body, nil
}

type pokeresponse[T any] interface {
	GetCount() int
	GetResults() []T
}

func make_api_call_single[T any](endpoint, query string, cache *pokecache.Cache) (*T, error) {
	baseURL := "https://pokeapi.co/api/v2/"
    path := endpoint + "/" + query
    body, err := make_get_request(baseURL, path, cache)
    if err != nil {
        return nil, err
    }
    if len(body) == 0 {
        return nil, errors.New("API call returned no data")
    }

    var data_out T  // Create a value of type T, not a pointer
    if err := json.Unmarshal(body, &data_out); err != nil {  // Pass address of the value
        return nil, err
    }
    return &data_out, nil
}

func make_api_call_collection[S any, T pokeresponse[S]](endpoint, query string, cache *pokecache.Cache) (*T, error) {
    baseURL := "https://pokeapi.co/api/v2/"
    path := endpoint + "/" + query
    body, err := make_get_request(baseURL, path, cache)
    if err != nil {
        return nil, err
    }
    if len(body) == 0 {
        return nil, errors.New("API call returned no data")
    }

    var data_out T  // Create a value of type T, not a pointer
    if err := json.Unmarshal(body, &data_out); err != nil {  // Pass address of the value
        return nil, err
    }
    return &data_out, nil  // Return address of the value
}
