package app

import (
	"bytes"
	"strings"
	"testing"
)

func BenchmarkRunLongStream(b *testing.B) {
	var builder strings.Builder
	for i := 0; i < 2000; i++ {
		builder.WriteString("100\n")
	}
	input := builder.String()

	for i := 0; i < b.N; i++ {
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		if got := run(nil, strings.NewReader(input), &stdout, &stderr); got != 0 {
			b.Fatalf("run() = %d, want 0, stderr = %q", got, stderr.String())
		}
	}
}
