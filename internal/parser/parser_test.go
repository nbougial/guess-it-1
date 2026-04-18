package parser

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLineReader(t *testing.T) {
	t.Run("reads lines with incrementing line numbers", func(t *testing.T) {
		reader := NewLineReader(strings.NewReader("189\n113\n121"))

		first, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if first.Number != 1 || first.Text != "189" {
			t.Fatalf("first line = %#v, want line 1 with text %q", first, "189")
		}

		second, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if second.Number != 2 || second.Text != "113" {
			t.Fatalf("second line = %#v, want line 2 with text %q", second, "113")
		}

		third, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if third.Number != 3 || third.Text != "121" {
			t.Fatalf("third line = %#v, want line 3 with text %q", third, "121")
		}
	})

	t.Run("returns eof after all input is consumed", func(t *testing.T) {
		reader := NewLineReader(strings.NewReader("42"))

		_, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}

		_, err = reader.ReadLine()
		if err != io.EOF {
			t.Fatalf("ReadLine() error = %v, want %v", err, io.EOF)
		}
	})

	t.Run("ignores trailing newline artifact", func(t *testing.T) {
		reader := NewLineReader(strings.NewReader("10\n20\n"))

		first, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if first.Text != "10" {
			t.Fatalf("first.Text = %q, want %q", first.Text, "10")
		}

		second, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if second.Text != "20" {
			t.Fatalf("second.Text = %q, want %q", second.Text, "20")
		}

		_, err = reader.ReadLine()
		if err != io.EOF {
			t.Fatalf("ReadLine() error = %v, want %v", err, io.EOF)
		}
	})

	t.Run("preserves edge whitespace for later parsing policy", func(t *testing.T) {
		reader := NewLineReader(strings.NewReader("  10  \n\t \n30"))

		first, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if first.Text != "  10  " {
			t.Fatalf("first.Text = %q, want %q", first.Text, "  10  ")
		}

		second, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if second.Number != 2 || second.Text != "\t " {
			t.Fatalf("second line = %#v, want line 2 with text %q", second, "\t ")
		}

		third, err := reader.ReadLine()
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if third.Text != "30" {
			t.Fatalf("third.Text = %q, want %q", third.Text, "30")
		}
	})
}

func TestParseStreamNumber(t *testing.T) {
	t.Run("parses trimmed numeric line", func(t *testing.T) {
		got, ok, err := ParseStreamNumber(StreamLine{Number: 4, Text: "  40.5 \t"})
		if err != nil {
			t.Fatalf("ParseStreamNumber() error = %v", err)
		}
		if !ok {
			t.Fatal("ParseStreamNumber() ok = false, want true")
		}
		if got != 40.5 {
			t.Fatalf("ParseStreamNumber() = %v, want %v", got, 40.5)
		}
	})

	t.Run("ignores blank line after trimming", func(t *testing.T) {
		got, ok, err := ParseStreamNumber(StreamLine{Number: 2, Text: " \t "})
		if err != nil {
			t.Fatalf("ParseStreamNumber() error = %v", err)
		}
		if ok {
			t.Fatal("ParseStreamNumber() ok = true, want false")
		}
		if got != 0 {
			t.Fatalf("ParseStreamNumber() = %v, want %v", got, 0)
		}
	})

	t.Run("returns deterministic error for invalid token", func(t *testing.T) {
		_, ok, err := ParseStreamNumber(StreamLine{Number: 3, Text: " abc "})
		if err == nil {
			t.Fatal("ParseStreamNumber() error = nil, want non-nil")
		}
		if ok {
			t.Fatal("ParseStreamNumber() ok = true, want false")
		}

		want := `error: invalid numeric input at line 3: "abc"`
		if err.Error() != want {
			t.Fatalf("ParseStreamNumber() error = %q, want %q", err.Error(), want)
		}
	})

	t.Run("rejects multiple tokens on one line", func(t *testing.T) {
		_, ok, err := ParseStreamNumber(StreamLine{Number: 5, Text: "10 20"})
		if err == nil {
			t.Fatal("ParseStreamNumber() error = nil, want non-nil")
		}
		if ok {
			t.Fatal("ParseStreamNumber() ok = true, want false")
		}

		want := `error: invalid numeric input at line 5: "10 20"`
		if err.Error() != want {
			t.Fatalf("ParseStreamNumber() error = %q, want %q", err.Error(), want)
		}
	})
}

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
