package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseNumbers parses whitespace-separated numbers from text.
func ParseNumbers(raw string) ([]float64, error) {
	// Fields handles spaces, tabs, and newlines uniformly.
	tokens := strings.Fields(raw)
	numbers := make([]float64, 0, len(tokens))

	for _, tok := range tokens {
		n, err := strconv.ParseFloat(tok, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q", tok)
		}
		numbers = append(numbers, n)
	}

	return numbers, nil
}
