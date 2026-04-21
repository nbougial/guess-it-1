package predictor

import (
	"math"

	"guess-it-1/internal/model"
	"guess-it-1/internal/stats"
)

const (
	defaultRecentWindow = 5
	minimumWidth        = 1.0
	recentTrendWindow   = 4
	madScaleFactor      = 1.4826
)

// Range is the integer prediction interval for the next expected value.
type Range struct {
	Lower int
	Upper int
}

// PredictNextRange returns a deterministic adaptive range for the next value.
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
	trend := averageDelta(history.Recent(recentTrendWindow))
	center := adaptiveCenter(summary, last, trend)

	deltas := successiveDeltas(window)
	width := adaptiveWidth(summary, window, deltas)

	return Range{
		Lower: int(math.Floor(center - width)),
		Upper: int(math.Ceil(center + width)),
	}, nil
}

func adaptiveCenter(summary model.StatsSummary, last, trend float64) float64 {
	blendedCenter := 0.5*summary.Average + 0.5*summary.Median
	projectedCenter := last + trend
	return 0.4*blendedCenter + 0.6*projectedCenter
}

func adaptiveWidth(summary model.StatsSummary, values, deltas []float64) float64 {
	robustSpread := medianAbsoluteDeviation(values) * madScaleFactor
	deltaMagnitude := averageAbsoluteDelta(values)
	deltaSpread := standardDeviationOrZero(deltas)

	width := 0.40*summary.StandardDeviation +
		0.20*deltaMagnitude +
		0.25*deltaSpread +
		0.15*robustSpread

	width = math.Max(width, minimumWidth)

	// Cap width so isolated outliers do not permanently explode the range.
	widthCap := math.Min(
		math.Max(minimumWidth, robustSpread*4+1),
		math.Max(minimumWidth, summary.StandardDeviation*2+deltaMagnitude+1),
	)
	if widthCap < minimumWidth {
		widthCap = minimumWidth
	}

	return math.Min(width, widthCap)
}

func averageDelta(values []float64) float64 {
	deltas := successiveDeltas(values)
	if len(deltas) == 0 {
		return 0
	}

	sum := 0.0
	for _, delta := range deltas {
		sum += delta
	}

	return sum / float64(len(deltas))
}

func successiveDeltas(values []float64) []float64 {
	if len(values) < 2 {
		return []float64{}
	}

	deltas := make([]float64, 0, len(values)-1)
	for i := 1; i < len(values); i++ {
		deltas = append(deltas, values[i]-values[i-1])
	}

	return deltas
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

func medianAbsoluteDeviation(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	summary, err := model.Summarize(values)
	if err != nil {
		return 0
	}

	deviations := make([]float64, 0, len(values))
	for _, value := range values {
		deviations = append(deviations, math.Abs(value-summary.Median))
	}

	median, err := stats.Median(deviations)
	if err != nil {
		return 0
	}

	return median
}

func standardDeviationOrZero(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	stdDev, err := stats.StandardDeviation(values)
	if err != nil {
		return 0
	}

	return stdDev
}
