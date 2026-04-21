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

func run(args []string, in io.Reader, out io.Writer, errOut io.Writer) int {
	machine := fsm.NewStreamingMachine()
	lineReader := parser.NewLineReader(in)
	history := model.NewHistoryWithLimit(rollingHistoryLimit)

	var currentLine parser.StreamLine
	var currentValue float64
	var currentRange predictor.Range

	for {
		switch machine.State() {
		case fsm.Start:
			if err := validateArgs(args); err != nil {
				return failStreaming(machine, errOut, err)
			}
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.ReadInput:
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
			history.Append(currentValue)
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.PredictRange:
			predicted, err := predictor.PredictNextRange(history)
			if err != nil {
				return failStreaming(machine, errOut, internalFailure(err))
			}
			currentRange = predicted
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.RenderOutput:
			if err := predictor.RenderRange(out, currentRange); err != nil {
				return failStreaming(machine, errOut, writeOutputError(err))
			}
			machine.TransitionWithSignal(fsm.Continue)

		case fsm.Done:
			return 0

		case fsm.Error:
			return 1

		default:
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
	machine.TransitionWithSignal(fsm.StepError)
	fmt.Fprintln(errOut, err.Error())
	return 1
}

func readInputError(err error) error {
	if isUserFacingError(err) {
		return err
	}
	return fmt.Errorf("error: failed to read stdin")
}

func writeOutputError(err error) error {
	if isUserFacingError(err) {
		return err
	}
	return fmt.Errorf("error: failed to write output")
}

func internalFailure(err error) error {
	if isUserFacingError(err) {
		return err
	}
	return fmt.Errorf("error: internal failure")
}

func isUserFacingError(err error) bool {
	if err == nil {
		return false
	}

	return strings.HasPrefix(err.Error(), "error:") || errors.Is(err, io.EOF)
}
