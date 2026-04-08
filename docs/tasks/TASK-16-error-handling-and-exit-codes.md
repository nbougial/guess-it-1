# TASK-16: Error Handling and Exit Codes

## Goal
Standardize user-facing failures and process exit behavior.

## Scope
- Define parser errors, stream read errors, and internal failures.
- Route all errors to stderr.
- Enforce deterministic message text.

## Deliverables
- Centralized error helpers and mapping rules.
- Tests for stderr assertions and exit code expectations.

## Acceptance Criteria
- Error text is predictable and actionable.
- Program exits non-zero on invalid input.
