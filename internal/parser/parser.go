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
		return "", fmt.Errorf("error: failed to read file %q: %w", path, err)
	}
	return string(content), nil
}

// ParseNumbers converts whitespace-separated tokens into float64 values.
func ParseNumbers(raw string) ([]float64, error) {
	tokens := strings.Fields(raw)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("error: input file has no numeric values")
	}

	numbers := make([]float64, 0, len(tokens))
	for i, token := range tokens {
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
