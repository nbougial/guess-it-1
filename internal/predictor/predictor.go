package predictor

import (
	"math"

	"guess-it-1/internal/model"
	"guess-it-1/internal/stats"
)

const (
	// The predictor uses short recent windows so it reacts to fresh behavior
	// rather than being dominated by distant historical values.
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
	// With no data, return a safe zero range instead of failing.
	if history == nil || history.Len() == 0 {
		return Range{Lower: 0, Upper: 0}, nil
	}

	// Use only a recent slice of history for most feature extraction so the
	// predictor can adapt more quickly to changing sequences.
	window := history.Recent(defaultRecentWindow)
	summary, err := model.Summarize(window)
	if err != nil {
		return Range{}, err
	}

	// The center answers "where do we think the next value will land?"
	// The width answers "how uncertain should we be around that center?"
	last, _ := history.Last()
	trend := averageDelta(history.Recent(recentTrendWindow))
	center := adaptiveCenter(summary, last, trend)

	deltas := successiveDeltas(window)
	width := adaptiveWidth(summary, window, deltas)

	// The external contract requires integer bounds, so the float interval is
	// expanded outward using floor/ceil before rendering.
	return Range{
		Lower: int(math.Floor(center - width)),
		Upper: int(math.Ceil(center + width)),
	}, nil
}

// adaptiveCenter blends two intuitions:
// 1. a stable "typical value" from the recent average and median
// 2. a forward projection based on the latest value and recent trend
// The projection gets slightly more weight so rising and falling sequences
// feel more responsive.
func adaptiveCenter(summary model.StatsSummary, last, trend float64) float64 {
	blendedCenter := 0.5*summary.Average + 0.5*summary.Median
	projectedCenter := last + trend
	return 0.4*blendedCenter + 0.6*projectedCenter
}

// adaptiveWidth estimates how wide the prediction band should be.
// It combines classic spread (standard deviation), step-to-step movement
// (delta magnitude and delta spread), and a robust spread estimate (MAD).
func adaptiveWidth(summary model.StatsSummary, values, deltas []float64) float64 {
	robustSpread := medianAbsoluteDeviation(values) * madScaleFactor
	deltaMagnitude := averageAbsoluteDelta(values)
	deltaSpread := standardDeviationOrZero(deltas)

	// Blend several notions of uncertainty into one width value.
	width := 0.40*summary.StandardDeviation +
		0.20*deltaMagnitude +
		0.25*deltaSpread +
		0.15*robustSpread

	// Stable sequences still need a non-zero interval.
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

// averageDelta captures the average signed change between successive values.
// Positive output suggests an upward trend; negative output suggests a decline.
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

// successiveDeltas converts a value series into the differences between
// neighboring values. Many trend and volatility features are easier to express
// on these deltas than on the raw values.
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

// averageAbsoluteDelta measures the typical step size regardless of direction.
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

// medianAbsoluteDeviation computes a robust spread estimate around the median.
// Unlike standard deviation, it is less sensitive to single extreme outliers.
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

// standardDeviationOrZero is a small convenience wrapper for optional slices.
// Several predictor features treat "no data" as zero spread instead of erroring.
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
