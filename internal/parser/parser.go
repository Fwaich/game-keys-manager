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
"XXXXX-XXXXX-XXXXX - GameName PLatform Region"
In each line
*/
func ParseFromTXT(filename string) *models.GameKeys { //TODO: return err instead log.Fatal
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	parsedData := &models.GameKeys{}

	var isFirstLine bool = true

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			log.Fatal("Invalid content format")
		}

		separator := " - "
		sepIndex := strings.Index(line, separator)
		if sepIndex == -1 {
			log.Fatal("Invalid content format")
		}

		cdKey := line[:sepIndex]
		parsedData.CDKeys = append(parsedData.CDKeys, cdKey)

		if isFirstLine {
			infoLine := line[sepIndex+len(separator):]
			parsedData.GameInfo = getKeysInfo(infoLine)
			isFirstLine = false
		}

	}

	return parsedData
}

func getKeysInfo(line string) (info models.GameInfo) {
	trimmedLine := strings.TrimSpace(line)
	words := strings.Fields(trimmedLine)
	if len(words) < 2 {
		log.Fatal("Invalid content format")
	}

	info = models.GameInfo{
		Region:   words[len(words)-1],
		Platform: words[len(words)-2],
		Title:    strings.Join(words[:len(words)-2], " "),
	}

	return info
}
