package fsm

// State represents one node in the application's execution graph.
// The app loop asks the machine for its current state and then performs the
// concrete work associated with that state.
type State string

const (
	// Start initializes run context before entering either legacy or streaming flow.
	Start State = "Start"

	// ReadInput reads one token/line from stdin in streaming mode.
	ReadInput State = "ReadInput"
	// ParseValue parses one streamed token into a numeric value.
	ParseValue State = "ParseValue"
	// UpdateHistory appends the latest parsed value to history.
	UpdateHistory State = "UpdateHistory"
	// PredictRange computes the next expected [lower, upper] range.
	PredictRange State = "PredictRange"

	// RenderOutput prints results to stdout.
	RenderOutput State = "RenderOutput"
	// Error is a terminal failure state.
	Error State = "Error"
	// Done is a terminal success state.
	Done State = "Done"

	// The states below are retained for legacy math-skills flow compatibility.
	// LoadFile loads raw input content from disk.
	LoadFile State = "LoadFile"
	// ParseNumbers converts raw input text into numeric values.
	ParseNumbers State = "ParseNumbers"
	// ValidateData confirms parsed values are usable for calculations.
	ValidateData State = "ValidateData"
	// ComputeStats calculates all required metrics.
	ComputeStats State = "ComputeStats"
)

// Next returns the next deterministic state based on the current state and error flag.
// This legacy transition graph is kept to avoid breaking previous app flow while
// the project migrates to streaming states.
func Next(current State, hasError bool) State {
	// Terminal states are stable; once reached they do not transition further.
	if current == Error || current == Done {
		return current
	}

	// Any state can move directly to Error when the current step fails.
	if hasError {
		return Error
	}

	// Deterministic happy-path transitions.
	switch current {
	case Start:
		return LoadFile
	case LoadFile:
		return ParseNumbers
	case ParseNumbers:
		return ValidateData
	case ValidateData:
		return ComputeStats
	case ComputeStats:
		return RenderOutput
	case RenderOutput:
		return Done
	default:
		return Error
	}
}

// Signal describes what happened while executing a streaming state.
// Instead of exposing the low-level details of each step, the app loop reports
// the outcome back to the FSM using one of these normalized signals.
type Signal string

const (
	// Continue means the current step succeeded and normal flow should continue.
	Continue Signal = "continue"
	// Skip means the current streamed input should be ignored and the loop should continue.
	Skip Signal = "skip"
	// InputEOF means stdin reached EOF while in ReadInput.
	InputEOF Signal = "eof"
	// StepError means the current step failed and should transition to Error.
	StepError Signal = "error"
)

// NextStreaming returns the next deterministic state for the streaming workflow.
// Each transition is explicit so the execution path stays easy to test and
// there is no hidden control flow in the app loop itself.
func NextStreaming(current State, signal Signal) State {
	// Terminal states remain stable.
	if current == Error || current == Done {
		return current
	}

	// Any active state can move directly to Error on failure.
	if signal == StepError {
		return Error
	}

	switch current {
	case Start:
		if signal == Continue {
			return ReadInput
		}
		return Error
	case ReadInput:
		switch signal {
		case Continue:
			return ParseValue
		case InputEOF:
			return Done
		default:
			return Error
		}
	case ParseValue:
		switch signal {
		case Continue:
			return UpdateHistory
		case Skip:
			return ReadInput
		}
		return Error
	case UpdateHistory:
		if signal == Continue {
			return PredictRange
		}
		return Error
	case PredictRange:
		if signal == Continue {
			return RenderOutput
		}
		return Error
	case RenderOutput:
		if signal == Continue {
			return ReadInput
		}
		return Error
	default:
		return Error
	}
}

// Machine holds the current state and moves through transitions.
type Machine struct {
	state State
}

// NewMachine creates a machine starting at Start.
func NewMachine() *Machine {
	return &Machine{state: Start}
}

// State returns the current machine state.
func (m *Machine) State() State {
	return m.state
}

// Transition advances the machine through the legacy graph.
func (m *Machine) Transition(hasError bool) State {
	m.state = Next(m.state, hasError)
	return m.state
}

// TransitionWithSignal advances the machine according to the streaming FSM graph.
// The caller executes the current state, turns the result into a Signal, and
// hands that signal back to the machine to select the next state.
func (m *Machine) TransitionWithSignal(signal Signal) State {
	m.state = NextStreaming(m.state, signal)
	return m.state
}

// NewStreamingMachine creates a machine for the streaming guess-it workflow.
func NewStreamingMachine() *Machine {
	return NewMachine()
}
