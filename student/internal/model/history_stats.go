package model

import "guess-it-1/internal/stats"

// StatsSummary exposes the small set of statistical features that the predictor
// needs from a slice of values.
type StatsSummary struct {
	Count             int
	Average           float64
	Median            float64
	Variance          float64
	StandardDeviation float64
}

// Stats computes reusable statistics for the full observed history.
func (h *History) Stats() (StatsSummary, error) {
	return Summarize(h.Values())
}

// RecentStats computes reusable statistics for up to the last n values.
func (h *History) RecentStats(n int) (StatsSummary, error) {
	return Summarize(h.Recent(n))
}

// Summarize computes the core metrics used by the predictor path.
// It delegates the actual formulas to internal/stats so the model package stays
// focused on packaging those metrics together.
func Summarize(values []float64) (StatsSummary, error) {
	avg, err := stats.Average(values)
	if err != nil {
		return StatsSummary{}, err
	}

	med, err := stats.Median(values)
	if err != nil {
		return StatsSummary{}, err
	}

	variance, err := stats.Variance(values)
	if err != nil {
		return StatsSummary{}, err
	}

	stdDev, err := stats.StandardDeviation(values)
	if err != nil {
		return StatsSummary{}, err
	}

	return StatsSummary{
		Count:             len(values),
		Average:           avg,
		Median:            med,
		Variance:          variance,
		StandardDeviation: stdDev,
	}, nil
}
