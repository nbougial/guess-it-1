package fsm

// State models a deterministic step in the CLI pipeline.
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

// NextState returns the next state based on current state and error signal.
func NextState(current State, hasError bool) State {
	// Terminal states are absorbing to prevent accidental re-entry.
	if current == Error || current == Done {
		return current
	}
	// Any handler error moves the machine to the single error sink state.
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
