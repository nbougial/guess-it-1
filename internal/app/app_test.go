package app

import "testing"

func TestRunReturnsNonZeroWhenArgumentMissing(t *testing.T) {
	if got := Run(nil); got == 0 {
		t.Fatalf("Run(nil) = %d, want non-zero", got)
	}
}

func TestRunReturnsNonZeroWhenArgumentCountIsInvalid(t *testing.T) {
	if got := Run([]string{"a.txt", "b.txt"}); got == 0 {
		t.Fatalf("Run([a.txt b.txt]) = %d, want non-zero", got)
	}
}

func TestRunReturnsZeroForSingleArgumentInSkeletonFlow(t *testing.T) {
	if got := Run([]string{"data.txt"}); got != 0 {
		t.Fatalf("Run([data.txt]) = %d, want 0", got)
	}
}
