# TASK-01: Foundation and FSM Skeleton

## Goal
Set up the initial Go CLI structure and define the finite state machine (FSM) states and transitions.

## Scope
- Create `main.go` entrypoint.
- Add initial `internal/fsm` package.
- Define states:
  - `Start`
  - `LoadFile`
  - `ParseNumbers`
  - `ValidateData`
  - `ComputeStats`
  - `RenderOutput`
  - `Error`
  - `Done`
- Implement deterministic transition rules.

## Deliverables
- Compilable project skeleton.
- FSM state types and transition logic.
- Tests for state transitions (success and error paths).

## Acceptance Criteria
- `go test ./...` includes FSM transition coverage.
- Invalid flow transitions to `Error`.
- Happy path reaches `Done`.
