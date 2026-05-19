package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jmastelpur/Pokedex/internal/pokecache"
)

type httpResponse struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []location `json:"results"`
}

type config struct {
	NextLocationUrl string
	PrevLocationUrl string
}

type location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type pokemon struct {
	Name   string
	Height int
	Weight int
	Stats  map[string]float64
	Types  []string
}

type Client struct {
	httpClient http.Client
	cache      pokecache.Cache
	pokedex    map[string]pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, *Client, string) error
}

func getCliCommands() map[string]cliCommand {
	var cliCommands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Display the next 20 locations of the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous 20 locations of the Pokemon world",
			callback:    commandMapBackwards,
		},
		"explore": {
			name:        "explore",
			description: "Explores a location in the Pokemon world",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a Pokemon in the current location",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a Pokemon in your Pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all Pokemon in your Pokedex",
			callback:    commandPokedex,
		},
	}
	return cliCommands
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit(cfg *config, client *Client, empty string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, client *Client, empty string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, command := range getCliCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

func commandMap(cfg *config, client *Client, empty string) error {
	var body []byte
	if cachedBytes, ok := client.cache.Get(cfg.NextLocationUrl); ok {
		body = cachedBytes
	} else {
		res, err := http.Get(cfg.NextLocationUrl)
		if err != nil {
			return fmt.Errorf("failed to fetch locations: %w", err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code: %d", res.StatusCode)
		}
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		client.cache.Add(cfg.NextLocationUrl, body)
	}

	var response httpResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to unmarshal locations: %w", err)
	}
	cfg.PrevLocationUrl = response.Previous
	cfg.NextLocationUrl = response.Next
	for _, loc := range response.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapBackwards(cfg *config, client *Client, empty string) error {

	if cfg.PrevLocationUrl == "" || cfg.PrevLocationUrl == "null" {
		fmt.Println("No previous locations available.")
		return nil
	}

	var body []byte
	if cachedBytes, ok := client.cache.Get(cfg.PrevLocationUrl); ok {
		body = cachedBytes
	} else {
		res, err := http.Get(cfg.PrevLocationUrl)
		if err != nil {
			return fmt.Errorf("failed to fetch locations: %w", err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code: %d", res.StatusCode)
		}
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
	}

	var response httpResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to unmarshal locations: %w", err)
	}
	cfg.PrevLocationUrl = response.Previous
	cfg.NextLocationUrl = response.Next
	for _, loc := range response.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandExplore(cfg *config, client *Client, areaName string) error {

	fmt.Printf("Exploring %s...\n", areaName)
	var body []byte
	if cachedBytes, ok := client.cache.Get(areaName); ok {
		body = cachedBytes
	} else {
		res, err := http.Get(fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", areaName))
		if err != nil {
			return fmt.Errorf("failed to fetch location area: %w", err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code: %d", res.StatusCode)
		}
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		client.cache.Add(areaName, body)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to unmarshal location area: %w", err)
	}

	if pokemonEncounters, ok := response["pokemon_encounters"].([]interface{}); ok {
		fmt.Println("Found Pokemon")
		for _, encounter := range pokemonEncounters {
			if encounterMap, ok := encounter.(map[string]interface{}); ok {
				if pokemon, ok := encounterMap["pokemon"].(map[string]interface{}); ok {
					fmt.Printf("- %s\n", pokemon["name"])
				}
			}
		}
	} else {
		fmt.Println("No Pokemon encounters found.")
	}
	return nil
}

func commandCatch(cfg *config, client *Client, pokemonName string) error {

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	var body []byte
	if cachedBytes, ok := client.cache.Get(pokemonName); ok {
		body = cachedBytes
	} else {
		res, err := http.Get(fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemonName))
		if err != nil {
			return fmt.Errorf("failed to fetch pokemon: %w", err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code: %d", res.StatusCode)
		}
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		client.cache.Add(pokemonName, body)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to unmarshal pokemon: %w", err)
	}
	captureChance := response["base_experience"].(float64) / 255.0

	if captureChance < rand.Float64() {
		fmt.Printf("%s was caught!\n", pokemonName)
		if _, exists := client.pokedex[pokemonName]; exists {
			fmt.Printf("%s is already in your Pokedex!\n", pokemonName)
			return nil
		}
		client.pokedex[pokemonName] = pokemon{
			Name:   pokemonName,
			Height: int(response["height"].(float64)),
			Weight: int(response["weight"].(float64)),
			Stats: map[string]float64{
				"hp":              response["stats"].([]interface{})[0].(map[string]interface{})["base_stat"].(float64),
				"attack":          response["stats"].([]interface{})[1].(map[string]interface{})["base_stat"].(float64),
				"defense":         response["stats"].([]interface{})[2].(map[string]interface{})["base_stat"].(float64),
				"special-attack":  response["stats"].([]interface{})[3].(map[string]interface{})["base_stat"].(float64),
				"special-defense": response["stats"].([]interface{})[4].(map[string]interface{})["base_stat"].(float64),
				"speed":           response["stats"].([]interface{})[5].(map[string]interface{})["base_stat"].(float64),
			},
			Types: []string{response["types"].([]interface{})[0].(map[string]interface{})["type"].(map[string]interface{})["name"].(string)},
		}
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}
	return nil
}

func commandInspect(cfg *config, client *Client, pokemonName string) error {

	if pokemon, exists := client.pokedex[pokemonName]; exists {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)
		fmt.Printf("Types: %s\n", strings.Join(pokemon.Types, ", "))
		fmt.Printf("Stats:\n")
		for statName, statValue := range pokemon.Stats {
			fmt.Printf("  %s: %.0f\n", statName, statValue)
		}

	} else {
		fmt.Printf("%s is not in your Pokedex. Try catching it first!\n", pokemonName)
	}
	return nil
}

func commandPokedex(cfg *config, client *Client, empty string) error {
	if len(client.pokedex) == 0 {
		fmt.Println("Your Pokedex is empty. Try catching some Pokemon first!")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for name := range client.pokedex {
		fmt.Printf("- %s\n", name)
	}
	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cfg := &config{}
	cfg.NextLocationUrl = "https://pokeapi.co/api/v2/location-area/"
	cacheInterval := 5 * time.Second
	client := Client{
		httpClient: http.Client{Timeout: 10 * time.Second},
		cache:      *pokecache.NewCache(cacheInterval),
		pokedex:    make(map[string]pokemon),
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		if len(cleanedInput) > 0 {
			commandName := cleanedInput[0]
			cliCommands := getCliCommands()
			if command, ok := cliCommands[commandName]; ok {
				err := command.callback(cfg, &client, strings.Join(cleanedInput[1:], " "))
				if err != nil {
					fmt.Printf("Error executing command: %s\n", err.Error())
				}
			} else {
				fmt.Printf("Unknown command: %s\n", commandName)
			}

		}
	}

}
