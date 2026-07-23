package parser

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Fwaich/game-keys-manager/internal/models"
)

/*
Works only with format:
"XXXXX-XXXXX-XXXXX - GameName PLatform Region"
In each line
*/
func ParseFromTXT(filename string) (*models.GameKeys, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("Open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	parsedData := &models.GameKeys{}

	var isFirstLine bool = true

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			return nil, fmt.Errorf("empty line encountred")
		}

		separator := " - "
		sepIndex := strings.Index(line, separator)
		if sepIndex == -1 {
			return nil, fmt.Errorf("separator %q not found in line %q", separator, line)
		}

		cdKey := line[:sepIndex]
		if cdKey != strings.TrimSpace(cdKey) || cdKey == "" {
			return nil, fmt.Errorf("incorrect key format in line: %s", line)
		}
		parsedData.CDKeys = append(parsedData.CDKeys, cdKey)

		if isFirstLine {
			infoLine := line[sepIndex+len(separator):]
			parsedData.GameInfo, err = getKeysInfo(infoLine)
			if err != nil {
				return nil, fmt.Errorf("line %s cannot be processed: %w", infoLine, err)
			}
			isFirstLine = false
		}

	}

	if isFirstLine {
		return nil, fmt.Errorf("file is empty or contains no valid data")
	}

	return parsedData, nil
}

func getKeysInfo(line string) (models.GameInfo, error) {
	trimmedLine := strings.TrimSpace(line)
	words := strings.Fields(trimmedLine)
	if len(words) < 2 {
		return models.GameInfo{}, fmt.Errorf("line lacks the minimum necessary information")
	}

	info := models.GameInfo{
		Region:   words[len(words)-1],
		Platform: words[len(words)-2],
		Title:    strings.Join(words[:len(words)-2], " "),
	}

	return info, nil
}
