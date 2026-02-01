package main

import (
	"io"
	"os"
	"fmt"
	"strings"
	//"net/url"
	"net/http"
	"encoding/json"
	"math/rand/v2"
	"github.com/Bashmaks/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, []string) error
}

type Config struct {
	Next		string
	Previous	string
}

type Area struct {
	Name		string	`json:"name"`
	Url			string	`json:"url"`
}

type AreaResult struct {
	Count		int		`json:"count"`
	Next		string	`json:"next"`
	Prev		string	`json:"previous"`
	Areas		[]Area	`json:"results"`
}

type Pokemon struct {
	Name		string	`json:"name"`
	Height		int		`json:"height"`
	Weight		int		`json:"weight"`
	Experience	int		`json:"base_experience"`
	Stats		[]Stat	`json:"stats"`
	Types		[]Type	`json:"types"`
}

type Stat struct {
	Value		int		`json:"base_stat"`
	Stat		Res		`json:"stat"`
}

type Res struct {
	Name		string	`json:"name"`
	Url			string	`json:"url"`
}

type Type struct {
	Slot		int		`json:"slot"`
	Type		Res		`json:"type"`
}

var registry map[string]cliCommand

var cache *pokecache.Cache

var pokedex map[string]Pokemon

func cleanInput(text string) []string {
	words := []string{}
	split := strings.Split(strings.TrimSpace(text), " ")
	for _,word := range split {
		tmp := strings.ToLower(strings.TrimSpace(word))
		if tmp != "" {
			words = append(words, tmp)
		}
	}
	return words;
}

func commandExit(_ *Config, _ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *Config, _ []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for key,value := range registry {
		fmt.Printf("%s: %s\n", key, value.description)
	}
	return nil
}

func commandPokedex(conf *Config, params []string) error {
	fmt.Println("Your Pokedex:")
	for name, _ := range pokedex {
		fmt.Println(" - ", name)
	}
	return nil
}

func commandInspect(conf *Config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("Missing parameter! Usage: inspect <pokemon name>")
	}
	name := params[0]
	pokemon, ok := pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.Value)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  -%s\n", t.Type.Name)
	}
	return nil
}

func commandCatch(conf *Config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("Missing parameter! Usage: catch <pokemon name>")
	}
	name := params[0]
	endpoint := "https://pokeapi.co/api/v2/pokemon/" + name
	data, err := queryEndpoint(endpoint)
	if err != nil {
		return err
	}

	if string(data[:9]) == "Not Found" {
		fmt.Printf("Pokemon <%s> not found...\n", name)
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", name)
    // decode the json data from the response
	// into a new Pokemon struct
	var pokemon Pokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
	    return err
	}
	if rand.IntN(255) > pokemon.Experience {
		// success
		fmt.Printf("%s was caught!\n", name)
		fmt.Println("You may now inspect it with the inspect command.")
		pokedex[name] = pokemon
	} else {
		// failure
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}

func commandExplore(conf *Config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("Missing parameter! Usage: explore <area name>")
	}
	area := params[0]
	fmt.Printf("Exploring %s...\n", area)

	endpoint := "https://pokeapi.co/api/v2/location-area/" + area
	data, err := queryEndpoint(endpoint)
	if err != nil {
		return err
	}

	if string(data[:9]) == "Not Found" {
		fmt.Printf("Unknown area <%s>...\n", area)
		return nil
	}

	pokemons, err := findPokemons(data)
	if err != nil {
		return err
	}
	if len(pokemons) == 0 {
		fmt.Println("No Pokemons found...")
	} else {
		fmt.Println("Found Pokemon:")
		for _, p := range pokemons {
			fmt.Printf(" - %s\n", p)
		}
	}
	return nil
}

func commandMap(conf *Config, _ []string) error {
	var endpoint string
	// pass
	if conf.Next == "" {
		endpoint = "https://pokeapi.co/api/v2/location-area/"
	} else {
		endpoint = conf.Next
	}

	result, err := unpackAreaResult(queryEndpoint(endpoint))
	if err != nil {
		return err
	}

	for _,area := range result.Areas {
		fmt.Println(area.Name)
	}
	conf.Next = result.Next
	conf.Previous = result.Prev

	return nil
}

func commandMapB(conf *Config, _ []string) error {
	var endpoint string
	// pass
	if conf.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	} else {
		endpoint = conf.Previous
	}

	result, err := unpackAreaResult(queryEndpoint(endpoint))
	if err != nil {
		return err
	}

	for _,area := range result.Areas {
		fmt.Println(area.Name)
	}
	conf.Next = result.Next
	conf.Previous = result.Prev

	return nil
}

func queryEndpoint(endpoint string) ([]byte, error) {
	res, err := http.Get(endpoint)

	// try cached result
	if data, ok := cache.Get(endpoint); ok {
		return data, nil
	}

	// not in cache, request anew
	if err != nil {
		fmt.Printf("error creating request: %v\n", err)
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	defer res.Body.Close()

	// read response body
	data, err := io.ReadAll(res.Body)
	if err != nil {
	    return nil, fmt.Errorf("error reading response: %w", err)
	}

	// add response body to cache
	cache.Add(endpoint, data)

	return data, nil
}

func unpackAreaResult(data []byte, err error) (AreaResult, error) {
	if err != nil {
		return AreaResult{}, err
	}

    // decode the json data from the response
	// into a new AreaResult struct
	var result AreaResult
	if err := json.Unmarshal(data, &result); err != nil {
	    return result, err
	}

	return result, nil
}

func findPokemons(data []byte) ([]string, error) {
    // decode the json data from the response
	// into a new struct
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
	    return nil, err
	}

	test, ok := result["pokemon_encounters"]
	if !ok {
		return nil, fmt.Errorf("Error parsing pokemon encounters!")
	}

	var pokemons []string
	for _, x := range test.([]interface{}) {
		switch x.(type) {
		case map[string]interface{}:
			if pokemon, ok := x.(map[string]interface{})["pokemon"]; ok {
				pokemons = append(pokemons, pokemon.(map[string]interface{})["name"].(string))
			}
		default:
			continue
		}
	}
	return pokemons, nil
}


