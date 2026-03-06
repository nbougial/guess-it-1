package fsm

import "testing"

func TestNextSuccessPath(t *testing.T) {
	tests := []struct {
		name    string
		current State
		want    State
	}{
		{name: "start", current: Start, want: LoadFile},
		{name: "load file", current: LoadFile, want: ParseNumbers},
		{name: "parse numbers", current: ParseNumbers, want: ValidateData},
		{name: "validate data", current: ValidateData, want: ComputeStats},
		{name: "compute stats", current: ComputeStats, want: RenderOutput},
		{name: "render output", current: RenderOutput, want: Done},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Next(tt.current, false)
			if got != tt.want {
				t.Fatalf("Next(%q, false) = %q, want %q", tt.current, got, tt.want)
			}
		})
	}
}

func TestNextErrorPath(t *testing.T) {
	tests := []struct {
		name    string
		current State
	}{
		{name: "start", current: Start},
		{name: "load file", current: LoadFile},
		{name: "parse numbers", current: ParseNumbers},
		{name: "validate data", current: ValidateData},
		{name: "compute stats", current: ComputeStats},
		{name: "render output", current: RenderOutput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Next(tt.current, true)
			if got != Error {
				t.Fatalf("Next(%q, true) = %q, want %q", tt.current, got, Error)
			}
		})
	}
}

func TestNextTerminalStates(t *testing.T) {
	if got := Next(Error, false); got != Error {
		t.Fatalf("Next(Error, false) = %q, want %q", got, Error)
	}

	if got := Next(Done, false); got != Done {
		t.Fatalf("Next(Done, false) = %q, want %q", got, Done)
	}
}

func TestMachineTransition(t *testing.T) {
	machine := NewMachine()
	if machine.State() != Start {
		t.Fatalf("initial state = %q, want %q", machine.State(), Start)
	}

	machine.Transition(false)
	if machine.State() != LoadFile {
		t.Fatalf("state after transition = %q, want %q", machine.State(), LoadFile)
	}

	machine.Transition(true)
	if machine.State() != Error {
		t.Fatalf("state after error transition = %q, want %q", machine.State(), Error)
	}
}
