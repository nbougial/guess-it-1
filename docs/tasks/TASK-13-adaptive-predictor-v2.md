# TASK-13: Adaptive Predictor V2

## Goal
Improve predictor quality with hybrid and recency-aware heuristics.

## Scope
- Blend mean + median for center.
- Incorporate recent delta volatility into width.
- Apply safety floor and optional cap strategies.

## Deliverables
- Updated predictor strategy with tunable constants.
- Tests for noisy and outlier scenarios.

## Acceptance Criteria
- Predictor remains stable and deterministic.
- Range quality improves vs baseline in fixture-based checks.
