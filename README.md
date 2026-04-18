# guess-it

`guess-it` is a Go CLI that reads one numeric value per line from `stdin` and, after each accepted input, prints a predicted integer range for the next value.

The current implementation is:
- deterministic for identical inputs
- FSM-driven
- test-first and heavily covered with unit, integration, and black-box CLI tests

## Features

- Streaming input from `stdin`
- Output format: `<lower> <upper>`
- Blank-line skipping for whitespace-only input lines
- Deterministic parse errors with line numbers
- Adaptive predictor based on recent mean, median, trend, volatility, and robust spread heuristics
- Rolling history cap to keep long-running streams bounded in memory

## Requirements

- Go installed (`go 1.25.6` as declared in `go.mod`)

## Usage

Basic example:

```bash
printf "10\n20\n30\n40\n" | go run .
```

Example output:

```txt
9 11
18 30
24 40
31 49
```

You can also type values interactively and finish with EOF:

```bash
go run .
```

Then enter values like:

```txt
100
105
103
```

## Input Contract

- Input source is `stdin`
- Each non-empty line must contain exactly one numeric value
- Leading/trailing whitespace is trimmed before parsing
- Blank or whitespace-only lines are ignored

Valid example:

```txt
189
113
121
```

Invalid example:

```txt
189
abc
121
```

## Output Contract

- One output line per accepted input line
- Exact format: `<lower> <upper>`
- Bounds are integers
- Output is machine-parseable and newline-terminated

## Error Handling

The program exits non-zero and writes errors to `stderr` for:
- unexpected CLI arguments
- invalid numeric input
- stdin read failures
- stdout write failures
- unexpected internal failures

Current error text examples:
- `error: expected no arguments: input is read from stdin`
- `error: invalid numeric input at line 2: "abc"`
- `error: failed to read stdin`
- `error: failed to write output`
- `error: internal failure`

## Prediction Notes

The current predictor is heuristic rather than model-trained. It uses:
- recent average and median
- last observed value
- recent trend
- standard deviation
- recent delta behavior
- robust spread via median absolute deviation

This makes it reasonably adaptive on trend/noisy streams, while tests also document where simpler baseline behavior still performs better on some fixture classes.

## Run Tests

```bash
go test ./...
```

Run benchmarks:

```bash
go test -run '^$' -bench . ./internal/app ./internal/predictor
```

## Project Structure

```text
guess-it/
├── README.md
├── docs/
│   ├── PRD.md
│   ├── ai-log.md
│   └── tasks/
├── go.mod
├── main.go
└── internal/
    ├── app/
    ├── fsm/
    ├── model/
    ├── parser/
    ├── predictor/
    └── stats/
```

## Key Files

- `main.go`: tiny CLI entrypoint
- `internal/app/app.go`: streaming orchestration loop
- `internal/fsm/fsm.go`: deterministic state transitions
- `internal/parser/parser.go`: stdin line reading and number parsing
- `internal/model/`: bounded history and stats adapters
- `internal/predictor/`: range prediction and rendering
- `docs/PRD.md`: project requirements and architecture notes
- `docs/ai-log.md`: implementation history by task/session

## Implementation Checklist

- `TASK-06` to `TASK-20` completed
- streaming stdin loop implemented
- adaptive predictor implemented
- strict output renderer implemented
- deterministic error handling implemented
- black-box CLI tests implemented
- performance guardrails and benchmarks implemented
