package predictor

import (
	"math"

	"mathskills/internal/model"
)

const (
	defaultRecentWindow = 5
	minimumWidth        = 1.0
)

// Range is the integer prediction interval for the next expected value.
type Range struct {
	Lower int
	Upper int
}

// PredictNextRange returns a deterministic baseline range for the next value.
func PredictNextRange(history *model.History) (Range, error) {
	if history == nil || history.Len() == 0 {
		return Range{Lower: 0, Upper: 0}, nil
	}

	window := history.Recent(defaultRecentWindow)
	summary, err := model.Summarize(window)
	if err != nil {
		return Range{}, err
	}

	last, _ := history.Last()
	center := (summary.Average + summary.Median + last) / 3
	width := math.Max(summary.StandardDeviation, averageAbsoluteDelta(window))
	width = math.Max(width, minimumWidth)

	return Range{
		Lower: int(math.Floor(center - width)),
		Upper: int(math.Ceil(center + width)),
	}, nil
}

func averageAbsoluteDelta(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}

	sum := 0.0
	for i := 1; i < len(values); i++ {
		sum += math.Abs(values[i] - values[i-1])
	}

	return sum / float64(len(values)-1)
}
