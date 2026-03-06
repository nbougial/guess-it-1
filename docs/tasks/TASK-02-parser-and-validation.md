# TASK-02: File Parsing and Input Validation

## Goal
Read input data from a file path argument and validate numeric content.

## Scope
- Read file content from CLI argument.
- Parse whitespace-separated numeric tokens.
- Handle line-based population files.
- Validate:
  - Missing argument
  - File not found / unreadable
  - Non-numeric token
  - Empty input / no valid numbers

## Deliverables
- `internal/parser` package for numeric parsing.
- Clear actionable error messages.
- Non-zero exit behavior on invalid input.

## Acceptance Criteria
- Valid numeric input is parsed into `[]float64`.
- Non-numeric token fails with explicit error.
- Empty/invalid input fails with explicit error.
