# TASK-04: CLI Integration and Rounded Output

## Goal
Integrate FSM, parser, and stats to produce final CLI output.

## Scope
- Wire end-to-end flow:
  - Load file
  - Parse numbers
  - Validate dataset
  - Compute stats
  - Render output
- Print rounded integer results in required format:
  - `Average: <int>`
  - `Median: <int>`
  - `Variance: <int>`
  - `Standard Deviation: <int>`

## Deliverables
- `internal/app` orchestration package.
- Output formatting and rounding logic.
- Error-state rendering with non-zero exit.

## Acceptance Criteria
- CLI command works: `go run main.go data.txt`.
- Output labels and line order match requirements.
- Values are rounded to nearest integers.
