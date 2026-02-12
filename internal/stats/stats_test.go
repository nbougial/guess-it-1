package stats

import (
	"math"
	"testing"
)

func TestCompute(t *testing.T) {
	result, err := Compute([]float64{1, 2, 3, 4})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !close(result.Average, 2.5) {
		t.Fatalf("average: expected 2.5, got %v", result.Average)
	}
	if !close(result.Median, 2.5) {
		t.Fatalf("median: expected 2.5, got %v", result.Median)
	}
	if !close(result.Variance, 1.25) {
		t.Fatalf("variance: expected 1.25, got %v", result.Variance)
	}
	if !close(result.StandardDeviation, math.Sqrt(1.25)) {
		t.Fatalf("stddev: expected %v, got %v", math.Sqrt(1.25), result.StandardDeviation)
	}
}

func TestComputeEmpty(t *testing.T) {
	_, err := Compute(nil)
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func close(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}
