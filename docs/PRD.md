# Product Requirements Document (PRD)

## Project
`math-skills` (Go CLI)

## Objective
Build a small command-line program in Go that calculates:
- Average
- Median
- Variance
- Standard deviation

The tool should be simple to run, deterministic, and easy to test.
Development approach must be TDD and architecture must follow an FSM design.

## Target User
- Student or developer who wants quick statistics from a list of numbers.

## Scope (MVP)
- Input: path to a text file (example: `data.txt`) passed as a CLI argument.
- Output: all four metrics printed in a readable format, rounded to the nearest integer.
- File format: one numeric value per line (or whitespace-separated numeric values).
- Use population formulas for variance and standard deviation (`n` denominator).
- Handle invalid input with clear error messages.

## Out of Scope (for now)
- Web UI/API.
- Advanced statistics (mode, percentiles, skewness, etc.).

## Functional Requirements
1. User can run a command like:
   - `go run main.go data.txt`
2. Program returns:
   - average
   - median
   - variance
   - standard deviation
   - each value rounded to the nearest integer in CLI output
3. Program reads all numeric values from the provided file.
4. Program validates:
   - File exists and is readable.
   - File contains at least one valid number.
   - Non-numeric tokens are reported as input errors.
5. On invalid input, program exits non-zero and prints actionable error text.
6. Program control flow must execute through FSM states.

## Non-Functional Requirements
- Language: Go (stable current version available in environment).
- Architecture: finite state machine (FSM) orchestration for CLI flow.
- Unit tests for calculation functions, parser behavior, and FSM transitions.
- TDD workflow: tests are written before production code for each feature.
- No external dependencies required for MVP.

## Architecture (FSM)
- The program flow is controlled by explicit states and transitions.
- Proposed states:
  - `Start`: entry point, validates CLI args.
  - `LoadFile`: opens and reads `data.txt`.
  - `ParseNumbers`: converts tokens to numeric values.
  - `ValidateData`: ensures at least one valid number exists.
  - `ComputeStats`: calculates average, median, variance, stddev.
  - `RenderOutput`: prints formatted results.
  - `Error`: prints actionable error and exits non-zero.
  - `Done`: successful exit.
- Transition rule:
  - Each state returns the next state or an error-state transition.
- Requirement:
  - State transition logic should be testable independently of I/O side effects.

## Development Method (TDD)
- For every feature, follow Red-Green-Refactor:
  - Red: write a failing test.
  - Green: implement minimal code to pass.
  - Refactor: improve structure while keeping tests green.
- Minimum test groups:
  - Math function tests.
  - File parsing tests.
  - FSM transition tests.
  - CLI integration tests (success + failure paths).

## CLI Proposal
- Command:
  - `go run main.go data.txt`
- Example:
  - `go run main.go data.txt`
- Output format (example):
  - `Average: 15`
  - `Median: 14`
  - `Variance: 5`
  - `Standard Deviation: 2`

## Acceptance Criteria
1. Given `data.txt` containing:
   - `1`
   - `2`
   - `3`
   - `4`
   running `go run main.go data.txt` outputs:
   - Average: `3`
   - Median: `3`
   - Variance: `1`
   - Standard Deviation: `1`
2. Missing file path argument returns a clear error and non-zero exit.
3. Non-existent file returns a clear error and non-zero exit.
4. Empty file (or file with no valid numbers) returns a clear error and non-zero exit.
5. Automated tests pass locally with `go test ./...`.
6. FSM transitions are covered for both success and error paths.
7. Work follows TDD sequencing (tests first, then implementation).

## Milestones
1. Define FSM states/transitions and scaffold Go module with `main.go`.
2. TDD cycle: add failing tests for state transitions and CLI argument validation.
3. Implement FSM runner and argument validation to satisfy tests.
4. TDD cycle: add failing tests for file loading/parsing and invalid token handling.
5. Implement file reader/parser to satisfy tests.
6. TDD cycle: add failing tests for `average`, `median`, `variance`, `stddev`.
7. Implement math package to satisfy tests.
8. Integrate compute/output states and finalize CLI behavior.
9. Final validation (`go test ./...`) and README usage update.
