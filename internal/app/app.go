package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"guess-it-1/internal/fsm"
	"guess-it-1/internal/model"
	"guess-it-1/internal/parser"
	"guess-it-1/internal/predictor"
)

const rollingHistoryLimit = 256

// Run executes the streaming CLI flow and returns the process exit code.
func Run(args []string) int {
	return run(args, os.Stdin, os.Stdout, os.Stderr)
}

// run wires the state machine to the real streaming dependencies.
// Keeping this helper separate from Run makes the workflow easy to test with
// in-memory readers and writers instead of real stdin/stdout/stderr.
func run(args []string, in io.Reader, out io.Writer, errOut io.Writer) int {
	// The FSM controls which step should execute next.
	machine := fsm.NewStreamingMachine()
	// The line reader preserves physical line numbers so parse errors can report
	// the exact offending input line back to the user.
	lineReader := parser.NewLineReader(in)
	// The history stores recent observations for the predictor while keeping
	// memory bounded for long-running streams.
	history := model.NewHistoryWithLimit(rollingHistoryLimit)

	// These variables carry the intermediate result of one loop iteration from
	// one state to the next.
	var currentLine parser.StreamLine
	var currentValue float64
	var currentRange predictor.Range

	for {
		switch machine.State() {
		case fsm.Start:
			// The CLI contract is stdin-only, so any positional arguments are
			// rejected before reading input.
			if err := validateArgs(args); err != nil {
				return failStreaming(machine, errOut, err)
			}
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.ReadInput:
			// Read exactly one physical line. EOF is not an error; it ends the run.
			line, err := lineReader.ReadLine()
			if err == io.EOF {
				machine.TransitionWithSignal(fsm.InputEOF)
				continue
			}
			if err != nil {
				return failStreaming(machine, errOut, readInputError(err))
			}
			currentLine = line
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.ParseValue:
			// Parse the current line into a numeric value. Blank lines are treated
			// as "skip this line and keep going" rather than as errors.
			value, ok, err := parser.ParseStreamNumber(currentLine)
			if err != nil {
				return failStreaming(machine, errOut, err)
			}
			if !ok {
				machine.TransitionWithSignal(fsm.Skip)
				continue
			}
			currentValue = value
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.UpdateHistory:
			// Once a value is accepted, it becomes part of the observed history
			// used to predict the next value.
			history.Append(currentValue)
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.PredictRange:
			// The predictor looks at the current history and estimates a range for
			// the next value that is likely to appear.
			predicted, err := predictor.PredictNextRange(history)
			if err != nil {
				return failStreaming(machine, errOut, internalFailure(err))
			}
			currentRange = predicted
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.RenderOutput:
			// Emit one machine-parseable range line for the just-computed prediction.
			if err := predictor.RenderRange(out, currentRange); err != nil {
				return failStreaming(machine, errOut, writeOutputError(err))
			}
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.Done:
			// EOF reached cleanly.
			return 0

		case fsm.Error:
			// This branch should normally be reached only through failStreaming.
			return 1

		default:
			// A defensive guard in case the machine somehow reaches an unknown state.
			return failStreaming(machine, errOut, fmt.Errorf("error: invalid state %q", machine.State()))
		}
	}
}

// validateArgs enforces stdin-only usage for the streaming app.
func validateArgs(args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("error: expected no arguments: input is read from stdin")
	}
	return nil
}

// failStreaming moves FSM to Error, prints error text, and returns non-zero exit code.
func failStreaming(machine *fsm.Machine, errOut io.Writer, err error) int {
	// Moving the FSM into Error keeps the control-flow model honest even though
	// the function returns immediately afterward.
	machine.TransitionWithSignal(fsm.StepError)
	fmt.Fprintln(errOut, err.Error())
	return 1
}

// readInputError converts unexpected low-level reader failures into the stable,
// user-facing message expected by tests and the CLI contract.
func readInputError(err error) error {
	if isUserFacingError(err) {
		return err
	}
	return fmt.Errorf("error: failed to read stdin")
}

// writeOutputError does the same normalization for stdout write failures.
func writeOutputError(err error) error {
	if isUserFacingError(err) {
		return err
	}
	return fmt.Errorf("error: failed to write output")
}

// internalFailure is used for unexpected application-level errors that should
// not leak implementation details to the user.
func internalFailure(err error) error {
	if isUserFacingError(err) {
		return err
	}
	return fmt.Errorf("error: internal failure")
}

// isUserFacingError detects errors that already match the external CLI contract
// and therefore should not be wrapped again.
func isUserFacingError(err error) bool {
	if err == nil {
		return false
	}

	return strings.HasPrefix(err.Error(), "error:") || errors.Is(err, io.EOF)
}
