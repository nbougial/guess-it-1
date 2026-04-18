package predictor

import (
	"bytes"
	"testing"
)

func TestFormatRange(t *testing.T) {
	t.Run("formats lower and upper with single space", func(t *testing.T) {
		got := FormatRange(Range{Lower: 120, Upper: 200})
		want := "120 200"
		if got != want {
			t.Fatalf("FormatRange() = %q, want %q", got, want)
		}
	})

	t.Run("formats negative bounds without labels", func(t *testing.T) {
		got := FormatRange(Range{Lower: -5, Upper: 8})
		want := "-5 8"
		if got != want {
			t.Fatalf("FormatRange() = %q, want %q", got, want)
		}
	})
}

func TestRenderRange(t *testing.T) {
	var output bytes.Buffer

	err := RenderRange(&output, Range{Lower: 31, Upper: 49})
	if err != nil {
		t.Fatalf("RenderRange() error = %v", err)
	}

	want := "31 49\n"
	if output.String() != want {
		t.Fatalf("RenderRange() output = %q, want %q", output.String(), want)
	}
}
