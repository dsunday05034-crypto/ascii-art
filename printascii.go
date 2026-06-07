package main

import (
	"os"
	"strings"
)

const (
	charHeight = 8
	separator  = 1
	startASCII = 32
	topOffset  = 1
)

// printAscii reads the banner file and generates ASCII art for the given input string.
func printAscii(banner string, input string) (string, error) {

	file, err := os.Open(banner)
	if err != nil {
		return "", err
	}

	defer file.Close()

	content, err := readFile(file)
	if err != nil {
		return "", err
	}

	bannerLines := strings.Split(content, "\n")

	input = strings.ReplaceAll(input, "\\n", "\n")

	if input == "" {
		return "", nil
	}

	if strings.ReplaceAll(input, "\n", "") == "" {
		return input, nil
	}

	inputLines := strings.Split(input, "\n")

	// Build the ASCII art result
	var result strings.Builder

	for _, line := range inputLines {
		if line == "" {
			result.WriteString("\n")
			continue
		}

		for row := 0; row < charHeight; row++ {
			for _, ch := range line {
				if ch < 32 || ch > 126 {
					continue
				}

				// Calculate the starting line for the character in the banner
				index := int(ch) - startASCII
				startLine := topOffset + index*(charHeight+separator)

				// Append the corresponding line from the banner for the current character
				if startLine+row < len(bannerLines) {
					result.WriteString(bannerLines[startLine+row])
				}
			}
			// Add a newline after each row of characters
			result.WriteString("\n")
		}
	}
	// return the final ASCII art result
	return result.String(), nil
}
