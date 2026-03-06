package stats

import (
	"math"
	"testing"
)

const floatTolerance = 1e-9

func TestAverage(t *testing.T) {
	tests := []struct {
		name    string
		input   []float64
		want    float64
		wantErr bool
	}{
		{name: "basic", input: []float64{1, 2, 3, 4}, want: 2.5},
		{name: "single value", input: []float64{10}, want: 10},
		{name: "empty", input: nil, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Average(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("Average() error = nil, want non-nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Average() error = %v", err)
			}
			assertAlmostEqual(t, got, tt.want)
		})
	}
}

func TestMedian(t *testing.T) {
	tests := []struct {
		name    string
		input   []float64
		want    float64
		wantErr bool
	}{
		{name: "odd count", input: []float64{3, 1, 2}, want: 2},
		{name: "even count", input: []float64{4, 1, 3, 2}, want: 2.5},
		{name: "single value", input: []float64{7}, want: 7},
		{name: "empty", input: []float64{}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Median(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("Median() error = nil, want non-nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Median() error = %v", err)
			}
			assertAlmostEqual(t, got, tt.want)
		})
	}
}

func TestMedianDoesNotMutateInput(t *testing.T) {
	input := []float64{9, 1, 5}
	_, err := Median(input)
	if err != nil {
		t.Fatalf("Median() error = %v", err)
	}

	want := []float64{9, 1, 5}
	for i := range want {
		if input[i] != want[i] {
			t.Fatalf("Median() mutated input at index %d: got %v, want %v", i, input[i], want[i])
		}
	}
}

func TestVariance(t *testing.T) {
	tests := []struct {
		name    string
		input   []float64
		want    float64
		wantErr bool
	}{
		{name: "population variance basic", input: []float64{1, 2, 3, 4}, want: 1.25},
		{name: "single value", input: []float64{5}, want: 0},
		{name: "empty", input: nil, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Variance(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("Variance() error = nil, want non-nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Variance() error = %v", err)
			}
			assertAlmostEqual(t, got, tt.want)
		})
	}
}

func TestStandardDeviation(t *testing.T) {
	tests := []struct {
		name    string
		input   []float64
		want    float64
		wantErr bool
	}{
		{name: "population stddev basic", input: []float64{1, 2, 3, 4}, want: math.Sqrt(1.25)},
		{name: "single value", input: []float64{5}, want: 0},
		{name: "empty", input: []float64{}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := StandardDeviation(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("StandardDeviation() error = nil, want non-nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("StandardDeviation() error = %v", err)
			}
			assertAlmostEqual(t, got, tt.want)
		})
	}
}

func assertAlmostEqual(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > floatTolerance {
		t.Fatalf("got %v, want %v", got, want)
	}
}
