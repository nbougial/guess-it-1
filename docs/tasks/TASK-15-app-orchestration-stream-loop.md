# TASK-15: App Orchestration Stream Loop

## Goal
Integrate FSM, parser, history, predictor, and renderer into one streaming loop.

## Scope
- Replace prior file-based one-shot flow with stdin loop.
- Maintain non-zero exits on errors.
- Keep `main.go` minimal.

## Deliverables
- Updated `internal/app` run loop.
- Integration coverage for multi-line stdin sessions.

## Acceptance Criteria
- One range line per valid input line.
- Clean `Done` on EOF.
