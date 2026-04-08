# TASK-07: Streaming FSM Redesign

## Goal
Adapt FSM from linear file-processing flow to continuous stdin loop flow.

## Scope
- Add/adjust states for read/parse/update/predict/render loop.
- Add EOF transition to `Done`.
- Preserve error transition to `Error` from any working state.

## Deliverables
- Updated `internal/fsm` states and transition rules.
- FSM tests for looping behavior and terminal conditions.

## Acceptance Criteria
- Happy path loops correctly.
- EOF exits cleanly.
- Errors transition deterministically to `Error`.
