# TASK-19: Performance and Memory Guardrails

## Goal
Keep predictor responsive for long streams.

## Scope
- Profile allocation hotspots in stream loop.
- Add optional rolling window mode to bound memory.
- Avoid unnecessary sorting/copying where possible.

## Deliverables
- Micro-benchmarks for critical predictor/stat paths.
- Documented complexity and guardrails.

## Acceptance Criteria
- Long-stream processing remains stable.
- No obvious performance regressions.
