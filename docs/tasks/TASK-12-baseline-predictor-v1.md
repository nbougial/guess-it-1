# TASK-12: Baseline Predictor V1

## Goal
Implement a first deterministic range predictor.

## Scope
- Compute center estimate (e.g., mean or median).
- Compute width estimate (e.g., stddev-driven with minimum floor).
- Render integer bounds.

## Deliverables
- `internal/predictor` package with initial `PredictNextRange` API.
- Unit tests for constant, increasing, and mixed sequences.

## Acceptance Criteria
- Always returns `lower <= upper`.
- Outputs deterministic ranges for fixed histories.
