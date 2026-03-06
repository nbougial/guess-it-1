package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFile(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "data.txt")
		if err := os.WriteFile(path, []byte("1\n2\n3"), 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}

		got, err := ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}

		if got != "1\n2\n3" {
			t.Fatalf("ReadFile() = %q, want %q", got, "1\n2\n3")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		_, err := ReadFile("does-not-exist.txt")
		if err == nil {
			t.Fatal("ReadFile() error = nil, want non-nil")
		}
		if !strings.Contains(err.Error(), "file not found") {
			t.Fatalf("ReadFile() error = %q, want message to contain %q", err.Error(), "file not found")
		}
	})
}

func TestParseNumbers(t *testing.T) {
	t.Run("parses whitespace separated numbers", func(t *testing.T) {
		raw := "10 20\n30\t40.5"
		got, err := ParseNumbers(raw)
		if err != nil {
			t.Fatalf("ParseNumbers() error = %v", err)
		}

		want := []float64{10, 20, 30, 40.5}
		if len(got) != len(want) {
			t.Fatalf("len(ParseNumbers()) = %d, want %d", len(got), len(want))
		}

		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("ParseNumbers()[%d] = %v, want %v", i, got[i], want[i])
			}
		}
	})

	t.Run("empty input", func(t *testing.T) {
		_, err := ParseNumbers("   \n\t  ")
		if err == nil {
			t.Fatal("ParseNumbers() error = nil, want non-nil")
		}
		if !strings.Contains(err.Error(), "no numeric values") {
			t.Fatalf("ParseNumbers() error = %q, want message to contain %q", err.Error(), "no numeric values")
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		_, err := ParseNumbers("1 2 abc 4")
		if err == nil {
			t.Fatal("ParseNumbers() error = nil, want non-nil")
		}
		if !strings.Contains(err.Error(), "invalid numeric token") {
			t.Fatalf("ParseNumbers() error = %q, want message to contain %q", err.Error(), "invalid numeric token")
		}
	})
}

func TestValidateNumbers(t *testing.T) {
	if err := ValidateNumbers([]float64{1}); err != nil {
		t.Fatalf("ValidateNumbers(non-empty) error = %v, want nil", err)
	}

	err := ValidateNumbers(nil)
	if err == nil {
		t.Fatal("ValidateNumbers(nil) error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "no numeric values") {
		t.Fatalf("ValidateNumbers(nil) error = %q, want message to contain %q", err.Error(), "no numeric values")
	}
}
