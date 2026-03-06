package app

import (
	"fmt"
	"math"
	"os"

	"mathskills/internal/fsm"
	"mathskills/internal/parser"
	"mathskills/internal/stats"
)

// Run executes the CLI flow and returns the process exit code.
func Run(args []string) int {
	machine := fsm.NewMachine()
	// Shared run context passed logically between FSM states.
	var inputPath string
	var raw string
	var numbers []float64
	var result metrics

	for {
		// Each case represents one explicit state in the FSM workflow.
		switch machine.State() {
		case fsm.Start:
			// Validate CLI argument count before any file I/O.
			if err := validateArgs(args); err != nil {
				return fail(machine, err)
			}
			inputPath = args[0]
			// Move to the next happy-path state.
			machine.Transition(false)

		case fsm.LoadFile:
			// Read file content from the path chosen in Start state.
			content, err := parser.ReadFile(inputPath)
			if err != nil {
				return fail(machine, err)
			}
			raw = content
			machine.Transition(false)

		case fsm.ParseNumbers:
			// Parse all whitespace-delimited values to float64.
			parsed, err := parser.ParseNumbers(raw)
			if err != nil {
				return fail(machine, err)
			}
			numbers = parsed
			machine.Transition(false)

		case fsm.ValidateData:
			// Guard against empty parsed results before calculations.
			if err := parser.ValidateNumbers(numbers); err != nil {
				return fail(machine, err)
			}
			machine.Transition(false)

		case fsm.ComputeStats:
			// Compute all required metrics in one place.
			computed, err := computeMetrics(numbers)
			if err != nil {
				return fail(machine, err)
			}
			result = computed
			machine.Transition(false)

		case fsm.RenderOutput:
			// Emit final output in the required line order/labels.
			renderOutput(result)
			machine.Transition(false)

		case fsm.Done:
			// Successful terminal state.
			return 0

		case fsm.Error:
			// Failure terminal state.
			return 1

		default:
			// Defensive fallback in case an unexpected state appears.
			return fail(machine, fmt.Errorf("error: invalid state %q", machine.State()))
		}
	}
}

// validateArgs enforces exactly one CLI argument (the input path).
func validateArgs(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("error: expected exactly one argument: input file path")
	}
	return nil
}

// fail moves FSM to Error, prints error text, and returns non-zero exit code.
func fail(machine *fsm.Machine, err error) int {
	machine.Transition(true)
	fmt.Fprintln(os.Stderr, err.Error())
	return 1
}

// metrics stores raw (non-rounded) computed values before rendering.
type metrics struct {
	average           float64
	median            float64
	variance          float64
	standardDeviation float64
}

// computeMetrics aggregates all statistics calculations for a parsed dataset.
func computeMetrics(numbers []float64) (metrics, error) {
	// Average
	avg, err := stats.Average(numbers)
	if err != nil {
		return metrics{}, err
	}

	// Median
	med, err := stats.Median(numbers)
	if err != nil {
		return metrics{}, err
	}

	// Population variance
	variance, err := stats.Variance(numbers)
	if err != nil {
		return metrics{}, err
	}

	// Population standard deviation
	stdDev, err := stats.StandardDeviation(numbers)
	if err != nil {
		return metrics{}, err
	}

	return metrics{
		average:           avg,
		median:            med,
		variance:          variance,
		standardDeviation: stdDev,
	}, nil
}

// renderOutput prints each metric label/value pair on its own line.
func renderOutput(result metrics) {
	fmt.Printf("Average: %d\n", roundToInt(result.average))
	fmt.Printf("Median: %d\n", roundToInt(result.median))
	fmt.Printf("Variance: %d\n", roundToInt(result.variance))
	fmt.Printf("Standard Deviation: %d\n", roundToInt(result.standardDeviation))
}

// roundToInt rounds to nearest integer using Go's math.Round semantics.
func roundToInt(value float64) int64 {
	return int64(math.Round(value))
}
