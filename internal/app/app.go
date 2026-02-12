package app

import (
	"fmt"
	"io"
	"os"

	"mathskills/internal/fsm"
	"mathskills/internal/parser"
	"mathskills/internal/stats"
)

// FileReader abstracts file reads for testability.
type FileReader interface {
	ReadFile(path string) ([]byte, error)
}

type osFileReader struct{}

func (osFileReader) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Run executes the CLI and returns process exit code.
func Run(args []string, stdout, stderr io.Writer, reader FileReader) int {
	if reader == nil {
		reader = osFileReader{}
	}

	ctx := &context{
		args:   args,
		stdout: stdout,
		stderr: stderr,
		reader: reader,
	}

	engine := engine{state: fsm.Start, ctx: ctx}
	finalState := engine.run()
	if finalState == fsm.Done {
		return 0
	}
	return 1
}

type context struct {
	args   []string
	stdout io.Writer
	stderr io.Writer
	reader FileReader
	// Fields below are populated incrementally by FSM handlers.
	path    string
	raw     string
	numbers []float64
	result  stats.Result
	err     error
}

type engine struct {
	state fsm.State
	ctx   *context
}

func (e *engine) run() fsm.State {
	for {
		// Terminal states stop the loop; Error also emits the collected message.
		if e.state == fsm.Done || e.state == fsm.Error {
			if e.state == fsm.Error {
				fmt.Fprintln(e.ctx.stderr, e.ctx.err)
			}
			return e.state
		}

		err := e.step()
		// Transition is centralized in fsm.NextState for deterministic flow.
		e.state = fsm.NextState(e.state, err != nil)
		if err != nil {
			e.ctx.err = err
		}
	}
}

func (e *engine) step() error {
	switch e.state {
	case fsm.Start:
		return e.handleStart()
	case fsm.LoadFile:
		return e.handleLoadFile()
	case fsm.ParseNumbers:
		return e.handleParseNumbers()
	case fsm.ValidateData:
		return e.handleValidateData()
	case fsm.ComputeStats:
		return e.handleComputeStats()
	case fsm.RenderOutput:
		return e.handleRenderOutput()
	default:
		return fmt.Errorf("invalid state: %s", e.state)
	}
}

func (e *engine) handleStart() error {
	// Keep CLI contract explicit and simple: single file path argument.
	if len(e.ctx.args) != 2 {
		return fmt.Errorf("usage: go run main.go data.txt")
	}
	e.ctx.path = e.ctx.args[1]
	return nil
}

func (e *engine) handleLoadFile() error {
	data, err := e.ctx.reader.ReadFile(e.ctx.path)
	if err != nil {
		return fmt.Errorf("failed to read file %q: %w", e.ctx.path, err)
	}
	e.ctx.raw = string(data)
	return nil
}

func (e *engine) handleParseNumbers() error {
	numbers, err := parser.ParseNumbers(e.ctx.raw)
	if err != nil {
		return err
	}
	e.ctx.numbers = numbers
	return nil
}

func (e *engine) handleValidateData() error {
	if len(e.ctx.numbers) == 0 {
		return fmt.Errorf("at least one number is required")
	}
	return nil
}

func (e *engine) handleComputeStats() error {
	result, err := stats.Compute(e.ctx.numbers)
	if err != nil {
		return err
	}
	e.ctx.result = result
	return nil
}

func (e *engine) handleRenderOutput() error {
	fmt.Fprintf(e.ctx.stdout, "Average: %v\n", e.ctx.result.Average)
	fmt.Fprintf(e.ctx.stdout, "Median: %v\n", e.ctx.result.Median)
	fmt.Fprintf(e.ctx.stdout, "Variance: %v\n", e.ctx.result.Variance)
	fmt.Fprintf(e.ctx.stdout, "Standard Deviation: %v\n", e.ctx.result.StandardDeviation)
	return nil
}
