# TASK-03: Statistics Engine

## Goal
Implement core statistical calculations for a population dataset.

## Scope
- Implement functions for:
  - Average
  - Median
  - Variance (population formula, denominator `n`)
  - Standard Deviation (population)
- Keep calculations independent from CLI/I/O.
- Prepare values for rounded integer output at render time.

## Deliverables
- `internal/stats` package with pure calculation functions.
- Unit tests for each formula and edge cases.

## Acceptance Criteria
- Known sample inputs return expected math results.
- Variance/stddev use population formulas.
- All tests pass.
