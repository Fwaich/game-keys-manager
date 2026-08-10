package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Fwaich/game-keys-manager/internal/database"
	"github.com/Fwaich/game-keys-manager/internal/parser"
	"github.com/Fwaich/game-keys-manager/internal/repository"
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

	gameKeys, err := parser.ParseFromTXT(filename)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Name:", gameKeys.Title)
	fmt.Println("Platform:", gameKeys.Platform)
	fmt.Println("Region:", gameKeys.Region)

	fmt.Println("Content:")
	for _, key := range gameKeys.CDKeys {
		fmt.Println(key)
	}

	fmt.Print("Number of keys: ")
	fmt.Println(len(gameKeys.CDKeys))

	db, err := database.Init()
	if err != nil {
		log.Fatal(err)
	}

	rep := repository.NewGameRepository(db)

	if err := rep.SaveGameKeys(gameKeys, 0.5); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Сохранено!!!")

}
