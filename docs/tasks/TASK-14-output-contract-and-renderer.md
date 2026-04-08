# TASK-14: Output Contract and Renderer

## Goal
Guarantee strict output formatting for judge-friendly CLI behavior.

## Scope
- Format output exactly as: `<lower> <upper>`.
- Ensure single space separation and newline termination.
- Ensure integer conversion is consistent (`floor/ceil` strategy).

## Deliverables
- Renderer helper in app/predictor boundary.
- Output formatting tests.

## Acceptance Criteria
- No label text in output lines.
- Output is machine-parseable and stable.
