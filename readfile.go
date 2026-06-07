package main

import (
	"bufio"
	"io"
	"strings"
)

// readFile reads the content of the provided reader and returns it as a string.
func readFile(s io.Reader) (string, error) {
	// Use a scanner to read the file line by line
	scanner := bufio.NewScanner(s)

	var result []string

	for scanner.Scan() {
		line := scanner.Text()
		result = append(result, line)
	}

	// Check for any scanning errors
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return strings.Join(result, "\n"), nil
}
