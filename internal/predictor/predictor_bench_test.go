package predictor

import (
	"testing"

	"mathskills/internal/model"
)

func BenchmarkPredictNextRange(b *testing.B) {
	history := model.NewHistoryWithLimit(256)
	for i := 0; i < 256; i++ {
		history.Append(float64(100 + (i % 17)))
	}

	for i := 0; i < b.N; i++ {
		if _, err := PredictNextRange(history); err != nil {
			b.Fatalf("PredictNextRange() error = %v", err)
		}
	}
}
