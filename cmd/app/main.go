package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Fwaich/game-keys-manager/internal/parser"
)

func main() {
	args := os.Args

	if len(args) <= 1 {
		log.Fatal("File not found in arguments")
	}

	if len(args) > 2 {
		log.Fatal("Incorrect input")
	}

	filename := args[1]

	gameKeys := parser.ParseFromTXT(filename)

	fmt.Println("Name: ", gameKeys.Title)

	for _, key := range gameKeys.CDKeys {
		fmt.Println(key)
	}

}
