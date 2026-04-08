# TASK-10: History Model and Windowing

## Goal
Create a reusable in-memory history model for prediction features.

## Scope
- Store observed values in order.
- Provide helpers for full history and optional recent window.
- Support safe access for small history sizes.

## Deliverables
- `internal/model` (or equivalent) history structure.
- Unit tests for append/access/window behavior.

## Acceptance Criteria
- No panic on small sample counts.
- Deterministic history behavior.
