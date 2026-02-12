package app

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

type fakeReader struct {
	content map[string]string
	err     error
}

func (f fakeReader) ReadFile(path string) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	data, ok := f.content[path]
	if !ok {
		return nil, errors.New("file not found")
	}
	return []byte(data), nil
}

func TestRunSuccess(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	reader := fakeReader{content: map[string]string{"data.txt": "1\n2\n3\n4\n"}}

	code := Run([]string{"math-skills", "data.txt"}, stdout, stderr, reader)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}

	out := stdout.String()
	for _, expected := range []string{"Average: 2.5", "Median: 2.5", "Variance: 1.25", "Standard Deviation:"} {
		if !strings.Contains(out, expected) {
			t.Fatalf("expected output to contain %q, got %q", expected, out)
		}
	}
}

func TestRunMissingArg(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	code := Run([]string{"math-skills"}, stdout, stderr, fakeReader{})
	if code == 0 {
		t.Fatal("expected non-zero exit code")
	}
	if !strings.Contains(stderr.String(), "usage") {
		t.Fatalf("expected usage error, got %q", stderr.String())
	}
}

func TestRunInvalidToken(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	reader := fakeReader{content: map[string]string{"data.txt": "1 two 3"}}

	code := Run([]string{"math-skills", "data.txt"}, stdout, stderr, reader)
	if code == 0 {
		t.Fatal("expected non-zero exit code")
	}
	if !strings.Contains(stderr.String(), "invalid number") {
		t.Fatalf("expected invalid number error, got %q", stderr.String())
	}
}

func TestRunEmptyFile(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	reader := fakeReader{content: map[string]string{"data.txt": " \n\t"}}

	code := Run([]string{"math-skills", "data.txt"}, stdout, stderr, reader)
	if code == 0 {
		t.Fatal("expected non-zero exit code")
	}
	if !strings.Contains(stderr.String(), "at least one number") {
		t.Fatalf("expected empty-data error, got %q", stderr.String())
	}
}
