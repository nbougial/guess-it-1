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
	var inputPath string
	var raw string
	var numbers []float64
	var result metrics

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

		case fsm.ComputeStats:
			computed, err := computeMetrics(numbers)
			if err != nil {
				return fail(machine, err)
			}
			result = computed
			machine.Transition(false)

		case fsm.RenderOutput:
			renderOutput(result)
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

type metrics struct {
	average           float64
	median            float64
	variance          float64
	standardDeviation float64
}

func computeMetrics(numbers []float64) (metrics, error) {
	avg, err := stats.Average(numbers)
	if err != nil {
		return metrics{}, err
	}

	med, err := stats.Median(numbers)
	if err != nil {
		return metrics{}, err
	}

	variance, err := stats.Variance(numbers)
	if err != nil {
		return metrics{}, err
	}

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

func renderOutput(result metrics) {
	fmt.Printf("Average: %d\n", roundToInt(result.average))
	fmt.Printf("Median: %d\n", roundToInt(result.median))
	fmt.Printf("Variance: %d\n", roundToInt(result.variance))
	fmt.Printf("Standard Deviation: %d\n", roundToInt(result.standardDeviation))
}

func roundToInt(value float64) int64 {
	return int64(math.Round(value))
}
