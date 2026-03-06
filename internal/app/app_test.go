package app

import (
	"os"
	"testing"
)

func TestRunReturnsNonZeroWhenArgumentMissing(t *testing.T) {
	if got := Run(nil); got == 0 {
		t.Fatalf("Run(nil) = %d, want non-zero", got)
	}
}

func TestRunReturnsNonZeroWhenArgumentCountIsInvalid(t *testing.T) {
	if got := Run([]string{"a.txt", "b.txt"}); got == 0 {
		t.Fatalf("Run([a.txt b.txt]) = %d, want non-zero", got)
	}
}

func TestRunReturnsNonZeroForMissingFile(t *testing.T) {
	if got := Run([]string{"does-not-exist.txt"}); got == 0 {
		t.Fatalf("Run([does-not-exist.txt]) = %d, want non-zero", got)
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
	if got := Run([]string{path}); got != 0 {
		t.Fatalf("Run([valid file]) = %d, want 0", got)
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
