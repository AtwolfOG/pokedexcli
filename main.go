package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/AtwolfOG/pokedexcli/internal"
	"github.com/AtwolfOG/pokedexcli/repl"
)
type Config struct{
    Next string
    Previous string
    cache *internal.Cache
}
var pokedex = map[string]internal.Pokemon{}
var cliCommands map[string]cliCommand
type cliCommand struct{
    name string
    description string
    callback func(*Config, string) error
}
func commandExit(_ *Config, argv string) error{
    fmt.Println("Closing the Pokedex... Goodbye!")
    os.Exit(0)
    return nil
}
func commandHelp(_ *Config, argv string) error{
    fmt.Println("Welcome to the Pokedex!")
    fmt.Println("Usage: ")
    fmt.Println()
    for _, value := range cliCommands{
        fmt.Printf("%s: %s\n", value.name, value.description)
    }
    return nil
}
func commandMap(config *Config, argv string) error{
    result,next, prev, err := internal.GetMap(config.Next, config.cache)
    if err != nil{ 
        return fmt.Errorf("An error occured: %w", err)
    }
    config.Next = next
    config.Previous = prev
    for _, val := range result {
        fmt.Println(val.Name)
    }
    return nil
}
    
func commandMapB(config *Config, argv string) error{
    result,next, prev, err := internal.GetMap(config.Previous, config.cache)
    if err != nil{ 
        return fmt.Errorf("An error occured: %w", err)
    }
    config.Next = next
    config.Previous = prev
    for _, val := range result {
        fmt.Println(val.Name)
    }
    return nil
}
func commandExplore(config *Config, argv string) error{
    if argv == ""{
        return fmt.Errorf("You have to provide a city to explore")
    }
    fmt.Println("Exploring pastoria-city-area...")
    const baseurl string = "https://pokeapi.co/api/v2/location-area/"
    pokemons, err := internal.GetCity(baseurl + argv, config.cache)
    if err != nil{
        return err
    }
    fmt.Println("Found Pokemon:")
    for _, val := range pokemons {
        fmt.Printf(" - %s\n",val.Name)
    }
    return nil
}
func commandCatch(config *Config, argv string) error{
    if argv == ""{
        return fmt.Errorf("You have to provide a pokemon to catch")
    }
    if val, ok := pokedex[argv]; ok{
        fmt.Println(val.Name, "is already in your pokedex")
        return nil
    }
    const baseurl string = "https://pokeapi.co/api/v2/pokemon/"
    pokemon, err := internal.GetPokeman(baseurl + argv, config.cache)
    if err != nil {
        return fmt.Errorf(err.Error())
    }
    chance := rand.Intn(pokemon.BaseExperience)
    fmt.Printf("Throwing a Pokeball at %s...\n", argv)
    if chance < 50 {
        pokedex[pokemon.Name] = pokemon
        fmt.Println(argv, " was caught!")
    }else {
        fmt.Println(argv, " escaped!")
    }
    return nil
}
func commandInspect(config *Config, argv string) error{
    if argv == ""{
        return fmt.Errorf("You have to provide a pokemon to inspect")
    }
    if val, ok := pokedex[argv];ok{
        fmt.Println("Name:", val.Name)
        fmt.Println("Height:", val.Height)
        fmt.Println("Weight:", val.Weight)
        fmt.Println("Stats:")
        for _, stat := range val.Stats{
            fmt.Printf("   -%s: %d\n", stat.Stat.Name, stat.BaseStat)
        }
        fmt.Println("Types:")
        for _, types := range val.Types{
            fmt.Printf("    - %s\n",types.Type.Name)
        }
        return nil
    }
    return fmt.Errorf("you have not caught that pokemon")
}
func commandPokedex(config *Config, argv string) error{
    fmt.Println("Your Pokedex:")
    for name := range pokedex{
        fmt.Println("   -", name)
    }
    return nil
}

func main(){
    cache := internal.NewCache(5 * time.Second)
    config := &Config{
        Next: "https://pokeapi.co/api/v2/location-area/",
        Previous: "https://pokeapi.co/api/v2/location-area/",
        cache: cache,
    }
    cliCommands = map[string]cliCommand{
        "exit": {
            name: "exit",
            description: "Exit the Pokedex",
            callback: commandExit,
        },
        "help": {
            name: "help",
            description: "Displays a help message",
            callback: commandHelp,
        },
        "map": {
            name: "map",
            description: "Displays the map of your current location",
            callback: commandMap,
        },
        "mapb": {
            name: "mapb",
            description: "Displays the map of your previous location",
            callback: commandMapB,
        },
        "explore": {
            name: "explore",
            description: "explore <area_name>       It returns the names of the pokemons encountered",
            callback: commandExplore,
        },
        "catch": {
            name: "catch",
            description: "catch <pokemon>       This catches a pokemon and adds it to your pokedex",
            callback: commandCatch,
        },
        "inspect": {
            name: "inspect",
            description: "inspect <pokemon>       This inspect a pokemon in your pokedex",
            callback: commandInspect,
        },
        "pokedex": {
            name: "pokedex",
            description: "List out all the pokemons that you have in your pokedex",
            callback: commandPokedex,
        },
    }
    rand.Seed(time.Now().Unix())
    scanner := bufio.NewScanner(os.Stdin)
    for {
        fmt.Print("pokedexcli > ")
        if !scanner.Scan(){
            break
        }
        text := scanner.Text()
        words := repl.CleanInput(text)
        if len(words) == 0 {
            continue
        }
        command, ok := cliCommands[words[0]]
        if !ok {
            fmt.Print("Unknown command\n")
            continue
        }
        var agrv string
        if len(words) > 1 {
            agrv = words[1]
        }
        err := command.callback(config, agrv)
        if err != nil {
            fmt.Println(err)
        }

    }
}

