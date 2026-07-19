package parser

import (
	"bufio"
	"log"
	"os"
	"strings"

	"github.com/Fwaich/game-keys-manager/internal/models"
)

/*
Works only with format:
XXXXX-XXXXX-XXXXX - GameName - %
*/
func ParseFromTXT(filename string) *models.GameKeys {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	keys := &models.GameKeys{
		Title:  "",
		CDKeys: []string{},
	}

	const separator = " - "

	for scanner.Scan() {
		line := scanner.Text()

		if !strings.Contains(line, separator) {
			continue
		}

		//TODO:check if the format right by the length of parts
		parts := strings.SplitN(line, separator, 3)

		currentKey := parts[0]
		keys.CDKeys = append(keys.CDKeys, currentKey)

		if keys.Title == "" && len(parts) > 1 {
			keys.Title = parts[1]
		}
	}

	return keys
}
