package parser

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// StreamLine represents one physical line read from a streamed input source.
// The raw text is preserved exactly as read so parsing policy can decide what
// to trim or reject, while Number keeps error reporting precise.
type StreamLine struct {
	Number int
	Text   string
}

// LineReader reads stdin-style input one line at a time while tracking line numbers.
type LineReader struct {
	scanner    *bufio.Scanner
	lineNumber int
}

// NewLineReader creates a line reader over any input stream for easy testing.
func NewLineReader(r io.Reader) *LineReader {
	return &LineReader{
		scanner: bufio.NewScanner(r),
	}
}

// ReadLine returns the next input line without its trailing newline.
// bufio.Scanner strips the newline for us, which matches the parser's needs.
func (r *LineReader) ReadLine() (StreamLine, error) {
	if r.scanner.Scan() {
		r.lineNumber++
		return StreamLine{
			Number: r.lineNumber,
			Text:   r.scanner.Text(),
		}, nil
	}

	if err := r.scanner.Err(); err != nil {
		return StreamLine{}, err
	}

	return StreamLine{}, io.EOF
}

// ParseStreamNumber parses one streamed line into a numeric value.
// The returned bool reports whether the line should be kept: blank lines are
// not errors, but they also do not produce a numeric value.
func ParseStreamNumber(line StreamLine) (float64, bool, error) {
	token := strings.TrimSpace(line.Text)
	if token == "" {
		return 0, false, nil
	}

	// strconv.ParseFloat already rejects malformed tokens such as multiple
	// numbers separated by spaces, which helps enforce the one-value-per-line rule.
	n, err := strconv.ParseFloat(token, 64)
	if err != nil {
		return 0, false, fmt.Errorf("error: invalid numeric input at line %d: %q", line.Number, token)
	}

	return n, true, nil
}

// ReadFile loads the raw input file content.
// This helper remains from the earlier file-based workflow and keeps its
// error messages deterministic for tests and compatibility.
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
// It is used by the legacy file-based flow and kept separate from the
// streaming parser that works line-by-line.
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
