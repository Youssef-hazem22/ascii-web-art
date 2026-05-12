package ascii

import (
	"errors"
	"os"
	"strings"
)

func Generate(input string, banner string) (string, error) {

	if input == "" {
		return "", errors.New("empty input")
	}

	filePath := "banners/" + banner + ".txt"

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", errors.New("banner file not found")
	}

	lines := splitData(string(data))
	asciiMap := createMap(lines)

	words := strings.Split(input, "\n")

	var result string

	for _, word := range words {
		output := buildASCII(word, asciiMap)
		for _, line := range output {
			result += line + "\n"
		}
	}

	return result, nil
}
func splitData(data string) []string {
	return strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n")
}

func createMap(lines []string) map[rune][]string {
	asciiMap := make(map[rune][]string)
	char := 32

	for i := 0; i+8 < len(lines); i += 9 {
		asciiMap[rune(char)] = lines[i+1 : i+9]
		char++
	}

	return asciiMap
}

func buildASCII(input string, asciiMap map[rune][]string) []string {
	output := make([]string, 8)

	for _, ch := range input {
		if val, ok := asciiMap[ch]; ok {
			for i := 0; i < 8; i++ {
				output[i] += val[i]
			}
		}
	}

	return output
}
