# TASK-11: Stats Reuse and Adapters

## Goal
Reuse `math-skills` statistical functions inside stream-based prediction.

## Scope
- Ensure average/median/variance/stddev can be used in predictor path.
- Add lightweight adapters if needed for subsets/windows.

## Deliverables
- Predictor-accessible stats utility layer.
- Tests confirming expected math outputs on sample windows.

## Acceptance Criteria
- Existing stats remain correct.
- Predictor can consume stats without duplicating logic.
