# TASK-18: CLI Integration Tests

## Goal
Validate full application behavior via stdin->stdout/stderr black-box tests.

## Scope
- Feed multi-line stdin input.
- Assert line counts and strict output format.
- Assert invalid-input failure behavior.

## Deliverables
- End-to-end tests for app run flow.
- Golden-output or pattern-based assertions.

## Acceptance Criteria
- Integration tests cover success and failure paths.
- `go test ./...` remains green.
