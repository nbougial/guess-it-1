package model

import (
	"math"
	"testing"
)

const statsTolerance = 1e-9

func TestHistoryStatsUsesFullHistory(t *testing.T) {
	history := NewHistory()
	history.Append(1)
	history.Append(2)
	history.Append(3)
	history.Append(4)

	got, err := history.Stats()
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if got.Count != 4 {
		t.Fatalf("Count = %d, want 4", got.Count)
	}
	assertAlmostEqual(t, got.Average, 2.5)
	assertAlmostEqual(t, got.Median, 2.5)
	assertAlmostEqual(t, got.Variance, 1.25)
	assertAlmostEqual(t, got.StandardDeviation, math.Sqrt(1.25))
}

func TestHistoryRecentStatsUsesWindow(t *testing.T) {
	history := NewHistory()
	history.Append(10)
	history.Append(20)
	history.Append(30)
	history.Append(40)

	got, err := history.RecentStats(2)
	if err != nil {
		t.Fatalf("RecentStats() error = %v", err)
	}

	if got.Count != 2 {
		t.Fatalf("Count = %d, want 2", got.Count)
	}
	assertAlmostEqual(t, got.Average, 35)
	assertAlmostEqual(t, got.Median, 35)
	assertAlmostEqual(t, got.Variance, 25)
	assertAlmostEqual(t, got.StandardDeviation, 5)
}

func TestHistoryRecentStatsUsesFullHistoryWhenWindowIsLarge(t *testing.T) {
	history := NewHistory()
	history.Append(5)
	history.Append(15)
	history.Append(25)

	got, err := history.RecentStats(10)
	if err != nil {
		t.Fatalf("RecentStats() error = %v", err)
	}

	if got.Count != 3 {
		t.Fatalf("Count = %d, want 3", got.Count)
	}
	assertAlmostEqual(t, got.Average, 15)
	assertAlmostEqual(t, got.Median, 15)
}

func TestSummarizeReturnsErrorForEmptyValues(t *testing.T) {
	_, err := Summarize(nil)
	if err == nil {
		t.Fatal("Summarize(nil) error = nil, want non-nil")
	}
}

func TestHistoryStatsReturnsErrorForEmptyHistory(t *testing.T) {
	history := NewHistory()

	_, err := history.Stats()
	if err == nil {
		t.Fatal("Stats() error = nil, want non-nil")
	}
}

func TestHistoryRecentStatsReturnsErrorForEmptyWindow(t *testing.T) {
	history := NewHistory()
	history.Append(10)
	history.Append(20)

	_, err := history.RecentStats(0)
	if err == nil {
		t.Fatal("RecentStats(0) error = nil, want non-nil")
	}
}

func assertAlmostEqual(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > statsTolerance {
		t.Fatalf("got %v, want %v", got, want)
	}
}
