# TASK-09: Parser for Streamed Numbers

## Goal
Parse each incoming line into numeric values with stable, actionable errors.

## Scope
- Trim whitespace.
- Parse numeric token to float64.
- Handle empty line and invalid token policy explicitly.

## Deliverables
- Stream parser function(s).
- Error format: `error: invalid numeric input at line <n>: "<token>"`.
- Parser unit tests.

## Acceptance Criteria
- Valid numeric lines parse successfully.
- Invalid lines return deterministic errors.
