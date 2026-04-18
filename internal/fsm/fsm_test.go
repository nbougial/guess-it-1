package fsm

import "testing"

func TestNextLegacySuccessPath(t *testing.T) {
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

func TestNextLegacyErrorPath(t *testing.T) {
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

func TestNextLegacyTerminalStates(t *testing.T) {
	if got := Next(Error, false); got != Error {
		t.Fatalf("Next(Error, false) = %q, want %q", got, Error)
	}

	if got := Next(Done, false); got != Done {
		t.Fatalf("Next(Done, false) = %q, want %q", got, Done)
	}
}

func TestLegacyMachineTransition(t *testing.T) {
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

func TestNextStreamingSuccessPath(t *testing.T) {
	tests := []struct {
		name    string
		current State
		signal  Signal
		want    State
	}{
		{name: "start", current: Start, signal: Continue, want: ReadInput},
		{name: "read input", current: ReadInput, signal: Continue, want: ParseValue},
		{name: "parse value", current: ParseValue, signal: Continue, want: UpdateHistory},
		{name: "parse value skip blank line", current: ParseValue, signal: Skip, want: ReadInput},
		{name: "update history", current: UpdateHistory, signal: Continue, want: PredictRange},
		{name: "predict range", current: PredictRange, signal: Continue, want: RenderOutput},
		{name: "render output loop", current: RenderOutput, signal: Continue, want: ReadInput},
		{name: "eof to done", current: ReadInput, signal: InputEOF, want: Done},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NextStreaming(tt.current, tt.signal)
			if got != tt.want {
				t.Fatalf("NextStreaming(%q, %q) = %q, want %q", tt.current, tt.signal, got, tt.want)
			}
		})
	}
}

func TestNextStreamingErrorPath(t *testing.T) {
	tests := []struct {
		name    string
		current State
	}{
		{name: "start", current: Start},
		{name: "read input", current: ReadInput},
		{name: "parse value", current: ParseValue},
		{name: "update history", current: UpdateHistory},
		{name: "predict range", current: PredictRange},
		{name: "render output", current: RenderOutput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NextStreaming(tt.current, StepError)
			if got != Error {
				t.Fatalf("NextStreaming(%q, StepError) = %q, want %q", tt.current, got, Error)
			}
		})
	}
}

func TestNextStreamingTerminalStates(t *testing.T) {
	if got := NextStreaming(Error, Continue); got != Error {
		t.Fatalf("NextStreaming(Error, Continue) = %q, want %q", got, Error)
	}

	if got := NextStreaming(Done, Continue); got != Done {
		t.Fatalf("NextStreaming(Done, Continue) = %q, want %q", got, Done)
	}
}

func TestStreamingMachineTransition(t *testing.T) {
	machine := NewStreamingMachine()
	if machine.State() != Start {
		t.Fatalf("initial state = %q, want %q", machine.State(), Start)
	}

	machine.TransitionWithSignal(Continue)
	if machine.State() != ReadInput {
		t.Fatalf("state after Start->Continue = %q, want %q", machine.State(), ReadInput)
	}

	machine.TransitionWithSignal(InputEOF)
	if machine.State() != Done {
		t.Fatalf("state after ReadInput->InputEOF = %q, want %q", machine.State(), Done)
	}
}
