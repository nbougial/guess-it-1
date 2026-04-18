package app

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunReturnsNonZeroWhenArgumentsAreProvided(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if got := run([]string{"data.txt"}, strings.NewReader(""), &stdout, &stderr); got == 0 {
		t.Fatalf("run([data.txt]) = %d, want non-zero", got)
	}

	want := "error: expected no arguments: input is read from stdin\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunReturnsZeroForEmptyInput(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if got := run(nil, strings.NewReader(""), &stdout, &stderr); got != 0 {
		t.Fatalf("run(empty stdin) = %d, want 0", got)
	}

	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty output", stdout.String())
	}
	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty output", stderr.String())
	}
}

func TestRunStreamsOnePredictionPerValidInputLine(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	input := "10\n20\n30\n40\n"
	if got := run(nil, strings.NewReader(input), &stdout, &stderr); got != 0 {
		t.Fatalf("run(valid stdin) = %d, want 0", got)
	}

	want := "" +
		"9 11\n" +
		"18 30\n" +
		"24 40\n" +
		"31 49\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty output", stderr.String())
	}
}

func TestRunIgnoresBlankLines(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	input := "10\n \n20\n\t\n"
	if got := run(nil, strings.NewReader(input), &stdout, &stderr); got != 0 {
		t.Fatalf("run(stdin with blank lines) = %d, want 0", got)
	}

	want := "" +
		"9 11\n" +
		"18 30\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty output", stderr.String())
	}
}

func TestRunReturnsNonZeroForInvalidNumericInput(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	input := "10\nabc\n30\n"
	if got := run(nil, strings.NewReader(input), &stdout, &stderr); got == 0 {
		t.Fatalf("run(invalid stdin) = %d, want non-zero", got)
	}

	wantStdout := "9 11\n"
	if stdout.String() != wantStdout {
		t.Fatalf("stdout = %q, want %q", stdout.String(), wantStdout)
	}

	wantStderr := "error: invalid numeric input at line 2: \"abc\"\n"
	if stderr.String() != wantStderr {
		t.Fatalf("stderr = %q, want %q", stderr.String(), wantStderr)
	}
}
