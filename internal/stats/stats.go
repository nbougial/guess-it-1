package stats

import (
	"fmt"
	"math"
	"sort"
)

// Average returns the arithmetic mean of numbers.
// It answers "what is the typical value if every observation contributes equally?"
func Average(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, fmt.Errorf("cannot compute average of empty dataset")
	}

	// Sum all values, then divide by population size.
	sum := 0.0
	for _, n := range numbers {
		sum += n
	}

	return sum / float64(len(numbers)), nil
}

// Median returns the middle value (or average of middle pair for even length).
// Because it depends on ordering rather than magnitude alone, it is often more
// robust than the average when outliers are present.
func Median(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, fmt.Errorf("cannot compute median of empty dataset")
	}

	// Work on a copy to keep the caller's slice unchanged.
	sorted := append([]float64(nil), numbers...)
	sort.Float64s(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		// Odd length: direct middle element.
		return sorted[mid], nil
	}

	// Even length: average the two center values.
	return (sorted[mid-1] + sorted[mid]) / 2, nil
}

// Variance returns population variance (denominator n).
// This measures how spread out the dataset is around its mean.
func Variance(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, fmt.Errorf("cannot compute variance of empty dataset")
	}

	mean, err := Average(numbers)
	if err != nil {
		return 0, err
	}

	// Population variance: sum squared deviations from mean, divide by n.
	squaredDiffSum := 0.0
	for _, n := range numbers {
		d := n - mean
		squaredDiffSum += d * d
	}

	return squaredDiffSum / float64(len(numbers)), nil
}

// StandardDeviation returns population standard deviation.
// It is the square root of variance and puts spread back into the same unit as
// the original observations.
func StandardDeviation(numbers []float64) (float64, error) {
	variance, err := Variance(numbers)
	if err != nil {
		return 0, err
	}

	return math.Sqrt(variance), nil
}
