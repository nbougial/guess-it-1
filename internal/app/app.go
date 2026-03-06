package app

import (
	"fmt"
	"os"

	"mathskills/internal/fsm"
)

// Run executes the CLI flow and returns the process exit code.
func Run(args []string) int {
	machine := fsm.NewMachine()
	if len(args) != 1 {
		machine.Transition(true)
		fmt.Fprintln(os.Stderr, "error: expected exactly one argument: input file path")
		return 1
	}

	for machine.State() != fsm.Done && machine.State() != fsm.Error {
		machine.Transition(false)
	}

	if machine.State() == fsm.Error {
		return 1
	}

	return 0
}
