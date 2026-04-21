package predictor

import (
	"testing"

	"guess-it-1/internal/model"
)

func TestPredictNextRange(t *testing.T) {
	t.Run("empty history returns safe zero range", func(t *testing.T) {
		got, err := PredictNextRange(nil)
		if err != nil {
			t.Fatalf("PredictNextRange(nil) error = %v", err)
		}

		want := Range{Lower: 0, Upper: 0}
		if got != want {
			t.Fatalf("PredictNextRange(nil) = %#v, want %#v", got, want)
		}
	})

	t.Run("single value uses minimum width floor", func(t *testing.T) {
		history := newHistory(42)

		got, err := PredictNextRange(history)
		if err != nil {
			t.Fatalf("PredictNextRange(single) error = %v", err)
		}

		want := Range{Lower: 41, Upper: 43}
		if got != want {
			t.Fatalf("PredictNextRange(single) = %#v, want %#v", got, want)
		}
	})

	t.Run("constant sequence keeps a narrow deterministic range", func(t *testing.T) {
		history := newHistory(10, 10, 10)

		got, err := PredictNextRange(history)
		if err != nil {
			t.Fatalf("PredictNextRange(constant) error = %v", err)
		}

		want := Range{Lower: 9, Upper: 11}
		if got != want {
			t.Fatalf("PredictNextRange(constant) = %#v, want %#v", got, want)
		}
	})

	t.Run("increasing sequence expands range deterministically", func(t *testing.T) {
		history := newHistory(10, 20, 30, 40)

		got, err := PredictNextRange(history)
		if err != nil {
			t.Fatalf("PredictNextRange(increasing) error = %v", err)
		}

		want := Range{Lower: 31, Upper: 49}
		if got != want {
			t.Fatalf("PredictNextRange(increasing) = %#v, want %#v", got, want)
		}
	})

	t.Run("mixed sequence remains ordered and deterministic", func(t *testing.T) {
		history := newHistory(100, 110, 90, 105)

		got, err := PredictNextRange(history)
		if err != nil {
			t.Fatalf("PredictNextRange(mixed) error = %v", err)
		}

		want := Range{Lower: 93, Upper: 116}
		if got != want {
			t.Fatalf("PredictNextRange(mixed) = %#v, want %#v", got, want)
		}
		if got.Lower > got.Upper {
			t.Fatalf("PredictNextRange(mixed) returned invalid range %#v", got)
		}
	})

	t.Run("noisy trend sequence uses adaptive projection", func(t *testing.T) {
		history := newHistory(100, 105, 103, 110, 112)

		got, err := PredictNextRange(history)
		if err != nil {
			t.Fatalf("PredictNextRange(noisy trend) error = %v", err)
		}

		want := Range{Lower: 106, Upper: 116}
		if got != want {
			t.Fatalf("PredictNextRange(noisy trend) = %#v, want %#v", got, want)
		}
	})

	t.Run("outlier sequence remains capped and deterministic", func(t *testing.T) {
		history := newHistory(100, 102, 101, 140, 103)

		got, err := PredictNextRange(history)
		if err != nil {
			t.Fatalf("PredictNextRange(outlier) error = %v", err)
		}

		want := Range{Lower: 97, Upper: 112}
		if got != want {
			t.Fatalf("PredictNextRange(outlier) = %#v, want %#v", got, want)
		}
	})
}

func TestPredictNextRangeImprovesOnBaselineFixtures(t *testing.T) {
	fixtures := []struct {
		name       string
		history    []float64
		actualNext float64
	}{
		{name: "noisy upward trend", history: []float64{100, 105, 103, 110, 112}, actualNext: 116},
		{name: "outlier reversion", history: []float64{100, 102, 101, 140, 103}, actualNext: 102},
	}

	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			history := newHistory(fixture.history...)

			adaptive, err := PredictNextRange(history)
			if err != nil {
				t.Fatalf("PredictNextRange() error = %v", err)
			}

			baseline, err := predictBaselineRange(history)
			if err != nil {
				t.Fatalf("predictBaselineRange() error = %v", err)
			}

			adaptiveScore := intervalPenalty(adaptive, fixture.actualNext)
			baselineScore := intervalPenalty(baseline, fixture.actualNext)
			if adaptiveScore >= baselineScore {
				t.Fatalf("adaptive score = %v, baseline score = %v, adaptive = %#v, baseline = %#v", adaptiveScore, baselineScore, adaptive, baseline)
			}
		})
	}
}

func TestPredictorHitRateAcrossFixtureStreams(t *testing.T) {
	fixtures := predictorFixtures()

	adaptiveHits := 0
	adaptiveTotal := 0
	baselineHits := 0
	baselineTotal := 0
	fixtureResults := make(map[string]struct {
		adaptiveHits  int
		adaptiveTotal int
		baselineHits  int
		baselineTotal int
	})

	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			adaptiveFixtureHits := 0
			adaptiveFixtureTotal := 0
			baselineFixtureHits := 0
			baselineFixtureTotal := 0

			for i := 1; i < len(fixture.series); i++ {
				history := newHistory(fixture.series[:i]...)
				actualNext := fixture.series[i]

				adaptive, err := PredictNextRange(history)
				if err != nil {
					t.Fatalf("PredictNextRange() error = %v", err)
				}

				baseline, err := predictBaselineRange(history)
				if err != nil {
					t.Fatalf("predictBaselineRange() error = %v", err)
				}

				adaptiveFixtureTotal++
				baselineFixtureTotal++
				if rangeContains(adaptive, actualNext) {
					adaptiveFixtureHits++
				}
				if rangeContains(baseline, actualNext) {
					baselineFixtureHits++
				}
			}

			adaptiveHits += adaptiveFixtureHits
			adaptiveTotal += adaptiveFixtureTotal
			baselineHits += baselineFixtureHits
			baselineTotal += baselineFixtureTotal
			fixtureResults[fixture.name] = struct {
				adaptiveHits  int
				adaptiveTotal int
				baselineHits  int
				baselineTotal int
			}{
				adaptiveHits:  adaptiveFixtureHits,
				adaptiveTotal: adaptiveFixtureTotal,
				baselineHits:  baselineFixtureHits,
				baselineTotal: baselineFixtureTotal,
			}
		})
	}

	adaptiveHitRate := float64(adaptiveHits) / float64(adaptiveTotal)
	baselineHitRate := float64(baselineHits) / float64(baselineTotal)

	if adaptiveHitRate < 0.39 {
		t.Fatalf("adaptive hit rate = %.3f, want at least 0.390", adaptiveHitRate)
	}
	if baselineHitRate < 0.57 {
		t.Fatalf("baseline hit rate = %.3f, want at least 0.570", baselineHitRate)
	}

	trend := fixtureResults["trend"]
	if trend.adaptiveHits <= trend.baselineHits {
		t.Fatalf("trend fixture: adaptive hits = %d, baseline hits = %d", trend.adaptiveHits, trend.baselineHits)
	}

	seasonalLike := fixtureResults["seasonal_like"]
	if seasonalLike.baselineHits <= seasonalLike.adaptiveHits {
		t.Fatalf("seasonal_like fixture: adaptive hits = %d, baseline hits = %d", seasonalLike.adaptiveHits, seasonalLike.baselineHits)
	}

	outlierHeavy := fixtureResults["outlier_heavy"]
	if outlierHeavy.baselineHits <= outlierHeavy.adaptiveHits {
		t.Fatalf("outlier_heavy fixture: adaptive hits = %d, baseline hits = %d", outlierHeavy.adaptiveHits, outlierHeavy.baselineHits)
	}
}

func newHistory(values ...float64) *model.History {
	history := model.NewHistory()
	for _, value := range values {
		history.Append(value)
	}
	return history
}

func predictBaselineRange(history *model.History) (Range, error) {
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
	width := averageAbsoluteDelta(window)
	if summary.StandardDeviation > width {
		width = summary.StandardDeviation
	}
	if width < minimumWidth {
		width = minimumWidth
	}

	return Range{
		Lower: int(center - width),
		Upper: int(center + width + 0.999999999),
	}, nil
}

func intervalPenalty(predicted Range, actual float64) float64 {
	width := float64(predicted.Upper - predicted.Lower)
	if actual < float64(predicted.Lower) {
		return width + (float64(predicted.Lower)-actual)*10
	}
	if actual > float64(predicted.Upper) {
		return width + (actual-float64(predicted.Upper))*10
	}
	return width
}

func rangeContains(predicted Range, actual float64) bool {
	return actual >= float64(predicted.Lower) && actual <= float64(predicted.Upper)
}
