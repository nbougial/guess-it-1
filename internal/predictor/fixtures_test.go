package predictor

type predictorFixture struct {
	name   string
	series []float64
}

func predictorFixtures() []predictorFixture {
	return []predictorFixture{
		{
			name:   "constant",
			series: []float64{10, 10, 10, 10, 10, 10, 10},
		},
		{
			name:   "trend",
			series: []float64{10, 20, 30, 40, 50, 60, 70},
		},
		{
			name:   "seasonal_like",
			series: []float64{100, 110, 100, 110, 100, 110, 100, 110},
		},
		{
			name:   "noisy",
			series: []float64{100, 105, 103, 110, 112, 109, 115, 117},
		},
		{
			name:   "outlier_heavy",
			series: []float64{100, 102, 101, 140, 103, 99, 145, 101},
		},
	}
}
