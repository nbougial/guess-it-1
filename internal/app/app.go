package app

import (
	"fmt"
	"os"

	"mathskills/internal/fsm"
	"mathskills/internal/parser"
)

// Run executes the CLI flow and returns the process exit code.
func Run(args []string) int {
	machine := fsm.NewMachine()
	var inputPath string
	var raw string
	var numbers []float64

	for {
		switch machine.State() {
		case fsm.Start:
			if err := validateArgs(args); err != nil {
				return fail(machine, err)
			}
			inputPath = args[0]
			machine.Transition(false)

		case fsm.LoadFile:
			content, err := parser.ReadFile(inputPath)
			if err != nil {
				return fail(machine, err)
			}
			raw = content
			machine.Transition(false)

		case fsm.ParseNumbers:
			parsed, err := parser.ParseNumbers(raw)
			if err != nil {
				return fail(machine, err)
			}
			numbers = parsed
			machine.Transition(false)

		case fsm.ValidateData:
			if err := parser.ValidateNumbers(numbers); err != nil {
				return fail(machine, err)
			}
			machine.Transition(false)

		case fsm.ComputeStats, fsm.RenderOutput:
			// Task 01/02: computation and rendering are implemented in later tasks.
			machine.Transition(false)

		case fsm.Done:
			return 0

		case fsm.Error:
			return 1

		default:
			return fail(machine, fmt.Errorf("error: invalid state %q", machine.State()))
		}
	}
}

func validateArgs(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("error: expected exactly one argument: input file path")
	}
	return nil
}

func fail(machine *fsm.Machine, err error) int {
	machine.Transition(true)
	fmt.Fprintln(os.Stderr, err.Error())
	return 1
}
