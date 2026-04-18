# Product Requirements Document (PRD)

## Project
`guess-it` (Go CLI) - continuation of `math-skills`

## Objective
Build a command-line program in Go that reads one number at a time from standard input and, after each input, prints a predicted range for the next number.

The prediction engine should reuse and extend concepts from `math-skills` (average, median, variance, standard deviation) to generate practical, adaptive ranges over time.

## Problem Statement
Given a numeric stream:

```text
189
113
121
114
145
110
...
```

the program treats line index as `x` and value as `y`, then outputs a range (`lower upper`) expected to contain the next value.

Example interaction shape:

```text
189
120 200
113
160 230
121
110 140
...
```

Ranges do not need to be perfect. The goal is to produce increasingly useful guesses by applying statistical logic over observed history.

## Target Users
- Students practicing statistics and prediction heuristics.
- Developers learning streaming CLI design in Go.
- Users who want a lightweight terminal predictor for sequential numeric data.

## Scope (MVP)
- Read numeric values line-by-line from `stdin` until EOF.
- For each valid input number, print one prediction range for the *next* number.
- Output format is exactly: `<lower> <upper>` (single space separator).
- Keep deterministic behavior for identical inputs.
- Reuse/port `math-skills` statistical functions where applicable.
- Use FSM orchestration for execution flow.
- Follow TDD (tests first).

## Out Of Scope (Initial Version)
- GUI / web interface.
- Machine-learning model training.
- Persisting model state across program runs.
- Multi-dimensional prediction.
- External dependencies beyond standard library.

## Functional Requirements
1. Program consumes standard input line-by-line.
2. Each non-empty line must parse as a number (float is acceptable internally).
3. After each accepted number, program prints one predicted range for the next value.
4. Range output uses integer bounds in one line:
   - `lower upper`
5. `lower` must be less than or equal to `upper`.
6. Program handles EOF gracefully and exits `0` on normal completion.
7. Invalid input token should produce a clear error to `stderr` and non-zero exit.
8. Prediction logic must use statistics from observed history (at minimum one of: average/median/variance/stddev).
9. Prediction logic should adapt as more samples are received.
10. FSM transitions must remain deterministic and testable independent of I/O.

## Non-Functional Requirements
- Language: Go.
- Architecture: finite state machine + pure/stateless helper functions where possible.
- Deterministic outputs for deterministic inputs.
- Test coverage for parser, predictor, FSM, and CLI integration.
- Maintainable package boundaries and small `main.go`.

## Input/Output Contract
### Input
- Source: `stdin`
- Shape: one numeric token per line (whitespace-trimmed)
- Example:
  - `189`
  - `113`
  - `121`

### Output
- One line per accepted input sample.
- Format:
  - `<lower> <upper>`
- Example:
  - `120 200`

### Errors
- Invalid number format:
  - `error: invalid numeric input at line <n>: "<token>"`
- Empty history edge cases must be handled internally (no panic).

## Prediction Strategy (MVP Proposal)
Use a hybrid heuristic so ranges are neither too narrow nor always too wide:
1. Center estimate:
   - weighted blend of recent mean and median.
2. Width estimate:
   - function of standard deviation and recent absolute deltas.
3. Safety floor:
   - minimum width to avoid zero-width ranges in stable sequences.
4. Integer rendering:
   - lower = `floor(center - width)`
   - upper = `ceil(center + width)`

This strategy is intentionally heuristic and may evolve through tests.

## Current Implementation Notes
- Input is read from `stdin`; CLI arguments are rejected.
- Blank or whitespace-only lines are ignored.
- Current implementation uses a bounded rolling history to keep long streams stable in memory.
- Predictor quality is measured in tests against fixture streams for constant, trend, seasonal-like, noisy, and outlier-heavy patterns.

## Suggested Package Architecture
- `main.go`
  - tiny entrypoint (`os.Exit(app.Run(...))`)
- `internal/app`
  - FSM-driven orchestration for streaming loop
- `internal/fsm`
  - states + transition rules
- `internal/parser`
  - stdin token parsing and validation helpers
- `internal/stats`
  - reusable math functions from `math-skills`
- `internal/predictor`
  - range estimation engine
- `internal/model` (optional)
  - stream history/window and derived features

## FSM (Streaming)
Proposed states:
- `Start`: initialize dependencies/context.
- `ReadInput`: read one line/token from stdin.
- `ParseValue`: convert input to numeric value.
- `UpdateHistory`: append sample/update rolling features.
- `PredictRange`: compute lower/upper for next sample.
- `RenderOutput`: print `lower upper`.
- `Done`: terminal success (EOF).
- `Error`: terminal failure.

Transitions:
- Happy path loops: `ReadInput -> ParseValue -> UpdateHistory -> PredictRange -> RenderOutput -> ReadInput`
- EOF from `ReadInput` transitions to `Done`
- Any step error transitions to `Error`

## TDD Plan
For each feature:
1. Red: add failing test.
2. Green: implement minimal behavior.
3. Refactor: clean up while keeping tests green.

Minimum test suites:
- FSM transition tests (loop + EOF + error).
- Parser tests (valid, invalid, edge whitespace).
- Predictor unit tests (monotonic, constant, noisy, outlier-heavy series).
- CLI integration tests (stdin fixtures -> exact stdout/stderr expectations).

## Acceptance Criteria
1. Given streamed numeric input lines, program emits one `lower upper` line per input sample.
2. Program exits `0` on EOF without runtime errors.
3. Invalid numeric line exits non-zero with deterministic error text.
4. Range line format is always valid and parseable as two integers.
5. Lower bound never exceeds upper bound.
6. Prediction uses statistical calculations from observed data.
7. `go test ./...` passes.
8. `main.go` remains minimal; orchestration stays outside `main`.

## Milestones
1. Define streaming FSM and context model.
2. Implement stdin reader and parser validations.
3. Port/reuse stats engine from `math-skills`.
4. Build first predictor heuristic and output renderer.
5. Integrate looping flow with EOF handling.
6. Add robust tests and finalize docs/examples.
