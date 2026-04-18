package predictor

import (
	"testing"

	"mathskills/internal/model"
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

		want := Range{Lower: 18, Upper: 42}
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

		want := Range{Lower: 87, Upper: 118}
		if got != want {
			t.Fatalf("PredictNextRange(mixed) = %#v, want %#v", got, want)
		}
		if got.Lower > got.Upper {
			t.Fatalf("PredictNextRange(mixed) returned invalid range %#v", got)
		}
	})
}

func newHistory(values ...float64) *model.History {
	history := model.NewHistory()
	for _, value := range values {
		history.Append(value)
	}
	return history
}
