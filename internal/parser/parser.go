package parser

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ReadFile loads the raw input file content.
func ReadFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		// Keep user-facing messages deterministic for testability and clarity.
		if os.IsNotExist(err) {
			return "", fmt.Errorf("error: file not found: %q", path)
		}
		if os.IsPermission(err) {
			return "", fmt.Errorf("error: permission denied reading file: %q", path)
		}
		return "", fmt.Errorf("error: failed to read file: %q", path)
	}
	return string(content), nil
}

// ParseNumbers converts whitespace-separated tokens into float64 values.
func ParseNumbers(raw string) ([]float64, error) {
	// strings.Fields handles spaces, tabs, and newlines as delimiters.
	tokens := strings.Fields(raw)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("error: input file has no numeric values")
	}

	// Preallocate using token count to avoid repeated reallocations.
	numbers := make([]float64, 0, len(tokens))
	for i, token := range tokens {
		// Parse each token independently to report exact failing position.
		n, err := strconv.ParseFloat(token, 64)
		if err != nil {
			return nil, fmt.Errorf("error: invalid numeric token at position %d: %q", i+1, token)
		}
		numbers = append(numbers, n)
	}

	return numbers, nil
}

// ValidateNumbers ensures at least one parsed value exists.
func ValidateNumbers(numbers []float64) error {
	if len(numbers) == 0 {
		return fmt.Errorf("error: input file has no numeric values")
	}
	return nil
}
