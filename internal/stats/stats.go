package stats

import (
	"errors"
	"math"
	"sort"
)

// Result holds calculated statistics.
type Result struct {
	Average           float64
	Median            float64
	Variance          float64
	StandardDeviation float64
}

// Compute calculates average, median, population variance, and population standard deviation.
func Compute(values []float64) (Result, error) {
	if len(values) == 0 {
		return Result{}, errors.New("at least one number is required")
	}

	// Compute once and reuse intermediates to keep calculations consistent.
	mean := average(values)
	med := median(values)
	variance := populationVariance(values, mean)

	return Result{
		Average:           mean,
		Median:            med,
		Variance:          variance,
		StandardDeviation: math.Sqrt(variance),
	}, nil
}

func average(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total / float64(len(values))
}

func median(values []float64) float64 {
	// Work on a copy so callers keep their original ordering.
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	n := len(sorted)
	mid := n / 2
	if n%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

func populationVariance(values []float64, mean float64) float64 {
	total := 0.0
	for _, v := range values {
		diff := v - mean
		total += diff * diff
	}
	return total / float64(len(values))
}
