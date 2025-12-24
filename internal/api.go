package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GetMap(url string, cache *Cache) ([]Result,string,string, error){
    if url == ""{
        return []Result{},"","", fmt.Errorf("you have reached the end")
    }
     data, ok := cache.Get(url);
    if !ok{
        res, err := http.Get(url)
    if err != nil{ return []Result{},"","", fmt.Errorf("Internal Server Error")}
    defer res.Body.Close()
    data, err = io.ReadAll(res.Body)
    if err != nil{ return []Result{},"","", fmt.Errorf("Internal Server Error")}
    cache.Add(url, data)
    }
    
    var pokeMap Location
    if err := json.Unmarshal(data,&pokeMap); err != nil{
        return []Result{},"","", fmt.Errorf("Json decoder error: %w", err)
    }
    return pokeMap.Results, pokeMap.Next, pokeMap.Previous, nil
}

func GetCity(url string, cache *Cache) ([]PokemonEnc, error){
    data, ok := cache.Get(url)
    if !ok{
        res, err := http.Get(url)
        if err != nil {
            return []PokemonEnc{}, fmt.Errorf("Internal Server Error: %w", err)
        }
        defer res.Body.Close()
        data, err = io.ReadAll(res.Body)
        if err != nil{
            return []PokemonEnc{}, fmt.Errorf("Internal Server Error: %w", err)
        }
        cache.Add(url, data)
    }
    var pokeCity ExploredCity
    if err := json.Unmarshal(data, &pokeCity); err != nil{
        return []PokemonEnc{}, fmt.Errorf("Json decoder error: %w", err)
    }
    pokemonEncs := []PokemonEnc{}
    for _, encounters := range pokeCity.PokemonEncounters{
        pokemonEncs = append(pokemonEncs, encounters.Pokemon)
    }
    return pokemonEncs, nil
}


func GetPokeman(url string, cache *Cache) (Pokemon, error){
    data, ok := cache.Get(url)
    if !ok{
        res, err := http.Get(url)
        if err != nil{
            return Pokemon{}, fmt.Errorf("Internal server: %w", err)
        }
        defer res.Body.Close()
        if res.StatusCode != http.StatusOK {
            return Pokemon{}, fmt.Errorf("povide a valid pokemon")
        }
        data, err = io.ReadAll(res.Body)
        if err != nil{
            return Pokemon{}, fmt.Errorf("Internal server: %w", err)
        }
        cache.Add(url, data)
    }
    var pokemon Pokemon
    if err := json.Unmarshal(data, &pokemon); err != nil {
        return Pokemon{}, fmt.Errorf("Json decoder error: %w", err)
    }
    return pokemon, nil
}