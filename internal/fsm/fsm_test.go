package fsm

import "testing"

func TestNextStateSuccessFlow(t *testing.T) {
	cases := []struct {
		current State
		next    State
	}{
		{Start, LoadFile},
		{LoadFile, ParseNumbers},
		{ParseNumbers, ValidateData},
		{ValidateData, ComputeStats},
		{ComputeStats, RenderOutput},
		{RenderOutput, Done},
	}

	for _, tc := range cases {
		got := NextState(tc.current, false)
		if got != tc.next {
			t.Fatalf("expected %s -> %s, got %s", tc.current, tc.next, got)
		}
	}
}

func TestNextStateErrorFlow(t *testing.T) {
	states := []State{Start, LoadFile, ParseNumbers, ValidateData, ComputeStats, RenderOutput}
	for _, s := range states {
		if got := NextState(s, true); got != Error {
			t.Fatalf("expected %s with error -> %s, got %s", s, Error, got)
		}
	}
}

func TestNextStateTerminalStatesStayTerminal(t *testing.T) {
	if got := NextState(Error, false); got != Error {
		t.Fatalf("expected Error to stay Error, got %s", got)
	}
	if got := NextState(Done, false); got != Done {
		t.Fatalf("expected Done to stay Done, got %s", got)
	}
}
