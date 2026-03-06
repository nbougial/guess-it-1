package fsm

// State represents a single step in the CLI workflow.
type State string

const (
	// Start validates command arguments and initializes run context.
	Start State = "Start"
	// LoadFile loads raw input content from disk.
	LoadFile State = "LoadFile"
	// ParseNumbers converts raw input text into numeric values.
	ParseNumbers State = "ParseNumbers"
	// ValidateData confirms parsed values are usable for calculations.
	ValidateData State = "ValidateData"
	// ComputeStats calculates all required metrics.
	ComputeStats State = "ComputeStats"
	// RenderOutput prints the final result format to stdout.
	RenderOutput State = "RenderOutput"
	// Error is a terminal failure state.
	Error State = "Error"
	// Done is a terminal success state.
	Done State = "Done"
)

// Next returns the next deterministic state based on the current state and error flag.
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

// Transition advances the machine by one step.
func (m *Machine) Transition(hasError bool) State {
	m.state = Next(m.state, hasError)
	return m.state
}
