package main

import (
	"os"
	"fmt"
	"time"
	"bufio"
	"github.com/Bashmaks/pokedexcli/internal/pokecache"
)

func init() {
	registry = make(map[string]cliCommand)
	pokedex = make(map[string]Pokemon)
	cache = pokecache.NewCache(30 * time.Second)

	registry["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	}
	registry["exit"] = cliCommand{
        name:        "exit",
        description: "Exit the Pokedex",
        callback:    commandExit,
    }
	registry["map"] = cliCommand{
        name:        "map",
        description: "List next page of location areas",
        callback:    commandMap,
    }
	registry["mapb"] = cliCommand{
        name:        "mapb",
        description: "List previous page of location areas",
        callback:    commandMapB,
    }
	registry["explore"] = cliCommand{
        name:        "explore",
        description: "List previous page of location areas",
        callback:    commandExplore,
    }
	registry["catch"] = cliCommand{
        name:        "catch",
        description: "Try catch pokemon",
        callback:    commandCatch,
    }
	registry["inspect"] = cliCommand{
        name:        "inspect",
        description: "Inspect pokemon",
        callback:    commandInspect,
    }
	registry["pokedex"] = cliCommand{
        name:        "pokedex",
        description: "Display your collection",
        callback:    commandPokedex,
    }
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	config := Config{}

	for {
	    fmt.Print("Pokedex > ")
	    if scanner.Scan() {
	        text := scanner.Text()
			words := cleanInput(text)
			if len(words) == 0 {
				continue
			}
			command := words[0]
			params := words[1:]
			if cmd, ok := registry[command]; ok {
				if err := cmd.callback(&config, params); err != nil {
					fmt.Printf("Error while executing command %s: %v\n", command, err)
				}
			} else {
				fmt.Println("Unknown command")
			}
	    }

	}
}

