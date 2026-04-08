# TASK-08: Stdin Reader and Line Tracking

## Goal
Implement robust line-based stdin ingestion with line-number context.

## Scope
- Read from `os.Stdin` until EOF.
- Track line numbers for diagnostics.
- Ignore trailing newline artifacts safely.

## Deliverables
- Reader helper(s) in parser/app layer.
- Tests for normal reads, EOF, and edge whitespace.

## Acceptance Criteria
- Input stream is consumed deterministically.
- Line numbers are available for parse errors.
