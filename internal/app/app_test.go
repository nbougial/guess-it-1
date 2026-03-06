package app

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestRunReturnsNonZeroWhenArgumentMissing(t *testing.T) {
	stderr := captureStderr(t, func() {
		if got := Run(nil); got == 0 {
			t.Fatalf("Run(nil) = %d, want non-zero", got)
		}
	})

	if !strings.Contains(stderr, "expected exactly one argument") {
		t.Fatalf("stderr = %q, want it to contain %q", stderr, "expected exactly one argument")
	}
}

func TestRunReturnsNonZeroWhenArgumentCountIsInvalid(t *testing.T) {
	if got := Run([]string{"a.txt", "b.txt"}); got == 0 {
		t.Fatalf("Run([a.txt b.txt]) = %d, want non-zero", got)
	}
}

func TestRunReturnsNonZeroForMissingFile(t *testing.T) {
	stderr := captureStderr(t, func() {
		if got := Run([]string{"does-not-exist.txt"}); got == 0 {
			t.Fatalf("Run([does-not-exist.txt]) = %d, want non-zero", got)
		}
	})

	if !strings.Contains(stderr, "file not found") {
		t.Fatalf("stderr = %q, want it to contain %q", stderr, "file not found")
	}
}

func TestRunReturnsNonZeroForInvalidTokenFile(t *testing.T) {
	path := writeTempFile(t, "1\n2\nabc\n4\n")
	if got := Run([]string{path}); got == 0 {
		t.Fatalf("Run([invalid token file]) = %d, want non-zero", got)
	}
}

func TestRunReturnsNonZeroForEmptyFile(t *testing.T) {
	path := writeTempFile(t, " \n\t ")
	if got := Run([]string{path}); got == 0 {
		t.Fatalf("Run([empty file]) = %d, want non-zero", got)
	}
}

func TestRunReturnsZeroForValidInputFile(t *testing.T) {
	path := writeTempFile(t, "1\n2\n3\n4\n")
	output := captureStdout(t, func() {
		if got := Run([]string{path}); got != 0 {
			t.Fatalf("Run([valid file]) = %d, want 0", got)
		}
	})

	want := "" +
		"Average: 3\n" +
		"Median: 3\n" +
		"Variance: 1\n" +
		"Standard Deviation: 1\n"
	if output != want {
		t.Fatalf("output = %q, want %q", output, want)
	}
}

func TestRunRoundsOutputToNearestInteger(t *testing.T) {
	path := writeTempFile(t, "2\n3\n4\n10\n")
	output := captureStdout(t, func() {
		if got := Run([]string{path}); got != 0 {
			t.Fatalf("Run([rounding file]) = %d, want 0", got)
		}
	})

	want := "" +
		"Average: 5\n" +
		"Median: 4\n" +
		"Variance: 10\n" +
		"Standard Deviation: 3\n"
	if output != want {
		t.Fatalf("output = %q, want %q", output, want)
	}
}

func writeTempFile(t *testing.T, content string) string {
	t.Helper()

	dir := t.TempDir()
	path := dir + "/data.txt"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	originalStdout := os.Stdout
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}

	os.Stdout = writePipe
	fn()

	if err := writePipe.Close(); err != nil {
		t.Fatalf("writePipe.Close() error = %v", err)
	}
	os.Stdout = originalStdout

	output, err := io.ReadAll(readPipe)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if err := readPipe.Close(); err != nil {
		t.Fatalf("readPipe.Close() error = %v", err)
	}

	return string(output)
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()

	originalStderr := os.Stderr
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}

	os.Stderr = writePipe
	fn()

	if err := writePipe.Close(); err != nil {
		t.Fatalf("writePipe.Close() error = %v", err)
	}
	os.Stderr = originalStderr

	output, err := io.ReadAll(readPipe)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if err := readPipe.Close(); err != nil {
		t.Fatalf("readPipe.Close() error = %v", err)
	}

	return string(output)
}
