package model

import "testing"

func TestNewHistoryStartsEmpty(t *testing.T) {
	history := NewHistory()

	if history.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", history.Len())
	}

	if got := history.Values(); len(got) != 0 {
		t.Fatalf("len(Values()) = %d, want 0", len(got))
	}

	if got, ok := history.Last(); ok || got != 0 {
		t.Fatalf("Last() = (%v, %v), want (0, false)", got, ok)
	}

	if history.MaxSize() != 0 {
		t.Fatalf("MaxSize() = %d, want 0", history.MaxSize())
	}
}

func TestNewHistoryWithLimit(t *testing.T) {
	history := NewHistoryWithLimit(3)

	if history.MaxSize() != 3 {
		t.Fatalf("MaxSize() = %d, want 3", history.MaxSize())
	}
}

func TestHistoryAppendPreservesOrder(t *testing.T) {
	history := NewHistory()
	history.Append(189)
	history.Append(113)
	history.Append(121)

	want := []float64{189, 113, 121}
	got := history.Values()
	assertFloatSliceEqual(t, got, want)
}

func TestHistoryValuesReturnsCopy(t *testing.T) {
	history := NewHistory()
	history.Append(10)
	history.Append(20)

	values := history.Values()
	values[0] = 999

	got := history.Values()
	want := []float64{10, 20}
	assertFloatSliceEqual(t, got, want)
}

func TestHistoryRecent(t *testing.T) {
	history := NewHistory()
	history.Append(189)
	history.Append(113)
	history.Append(121)
	history.Append(114)

	t.Run("returns last n values", func(t *testing.T) {
		got := history.Recent(2)
		want := []float64{121, 114}
		assertFloatSliceEqual(t, got, want)
	})

	t.Run("returns full history when window exceeds size", func(t *testing.T) {
		got := history.Recent(10)
		want := []float64{189, 113, 121, 114}
		assertFloatSliceEqual(t, got, want)
	})

	t.Run("returns empty slice for zero window", func(t *testing.T) {
		got := history.Recent(0)
		if len(got) != 0 {
			t.Fatalf("len(Recent(0)) = %d, want 0", len(got))
		}
	})

	t.Run("returns empty slice for negative window", func(t *testing.T) {
		got := history.Recent(-1)
		if len(got) != 0 {
			t.Fatalf("len(Recent(-1)) = %d, want 0", len(got))
		}
	})
}

func TestHistoryRecentReturnsCopy(t *testing.T) {
	history := NewHistory()
	history.Append(10)
	history.Append(20)
	history.Append(30)

	recent := history.Recent(2)
	recent[0] = 999

	got := history.Recent(2)
	want := []float64{20, 30}
	assertFloatSliceEqual(t, got, want)
}

func TestHistoryLast(t *testing.T) {
	history := NewHistory()

	if got, ok := history.Last(); ok || got != 0 {
		t.Fatalf("Last() on empty history = (%v, %v), want (0, false)", got, ok)
	}

	history.Append(145)
	history.Append(110)

	got, ok := history.Last()
	if !ok {
		t.Fatal("Last() ok = false, want true")
	}
	if got != 110 {
		t.Fatalf("Last() = %v, want %v", got, 110)
	}
}

func TestHistoryAppendDropsOldestValuesWhenLimitIsExceeded(t *testing.T) {
	history := NewHistoryWithLimit(3)
	history.Append(10)
	history.Append(20)
	history.Append(30)
	history.Append(40)
	history.Append(50)

	want := []float64{30, 40, 50}
	got := history.Values()
	assertFloatSliceEqual(t, got, want)
}

func assertFloatSliceEqual(t *testing.T, got, want []float64) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}
