package parser

import (
	"reflect"
	"testing"
)

func TestParseNumbersWhitespace(t *testing.T) {
	input := "1  2\n3\t4.5"
	got, err := ParseNumbers(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []float64{1, 2, 3, 4.5}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestParseNumbersInvalidToken(t *testing.T) {
	_, err := ParseNumbers("1 two 3")
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
}

func TestParseNumbersEmptyInput(t *testing.T) {
	got, err := ParseNumbers("   \n\t")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty slice, got %v", got)
	}
}
