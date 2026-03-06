package fsm

// State represents a single step in the CLI workflow.
type State string

const (
	Start        State = "Start"
	LoadFile     State = "LoadFile"
	ParseNumbers State = "ParseNumbers"
	ValidateData State = "ValidateData"
	ComputeStats State = "ComputeStats"
	RenderOutput State = "RenderOutput"
	Error        State = "Error"
	Done         State = "Done"
)

// Next returns the next deterministic state based on the current state and error flag.
func Next(current State, hasError bool) State {
	if current == Error || current == Done {
		return current
	}

	if hasError {
		return Error
	}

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
