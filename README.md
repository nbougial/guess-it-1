# guess-it

`guess-it` is a Go command-line program that reads numeric values from `stdin` and, after each accepted value, prints a predicted integer range for the next one.

The module name in this repository is `guess-it-1`.

## Project Goal

The program processes a numeric stream one line at a time and outputs predictions in this exact format:

```text
<lower> <upper>
```

Each output line is a guess for the next incoming value.

## How The Auditor Runs It

This project is intended to be delivered through the `student/` folder.

In the auditor environment, the student program is executed as:

```bash
./student/script.sh
```

The auditor sends a dataset to the program through `stdin` and expects:

- one prediction line per accepted input value
- exact output format: `<lower> <upper>`
- integer bounds only
- newline-terminated output

This repository includes a copied evaluator bundle in [`guess-it-dockerized/`](/home/student/guess-it-1/guess-it-dockerized) so the expected presentation and runtime contract can be inspected locally.

## Input Contract

- input source is `stdin`
- each non-empty line must contain exactly one numeric value
- leading and trailing whitespace are trimmed before parsing
- blank or whitespace-only lines are ignored

Valid example:

```text
189
113
121
```

Invalid example:

```text
189
abc
121
```

## Output Contract

- one line is printed for each accepted input value
- exact format: `<lower> <upper>`
- `lower` and `upper` are integers
- output is machine-parseable

Example:

```bash
printf "10\n20\n30\n40\n" | go run .
```

Example output:

```text
9 11
18 30
24 40
31 49
```

## Error Handling

The program exits non-zero and writes errors to `stderr` for:

- unexpected CLI arguments
- invalid numeric input
- stdin read failures
- stdout write failures
- unexpected internal failures

Current error text examples:

```text
error: expected no arguments: input is read from stdin
error: invalid numeric input at line 2: "abc"
error: failed to read stdin
error: failed to write output
error: internal failure
```

## Implementation Overview

The CLI is structured around a streaming finite state machine:

```text
Start -> ReadInput -> ParseValue -> UpdateHistory -> PredictRange -> RenderOutput
```

Main responsibilities:

- [`main.go`](/home/student/guess-it-1/main.go:1): minimal entrypoint
- [`internal/app/app.go`](/home/student/guess-it-1/internal/app/app.go:1): orchestration loop
- [`internal/fsm/fsm.go`](/home/student/guess-it-1/internal/fsm/fsm.go:1): deterministic state transitions
- [`internal/parser/parser.go`](/home/student/guess-it-1/internal/parser/parser.go:1): line reading and numeric parsing
- [`internal/model/`](/home/student/guess-it-1/internal/model): bounded history and statistical summaries
- [`internal/predictor/`](/home/student/guess-it-1/internal/predictor): prediction logic and output formatting
- [`internal/stats/stats.go`](/home/student/guess-it-1/internal/stats/stats.go:1): average, median, variance, and standard deviation helpers

The predictor is heuristic-based and uses recent mean, median, trend, volatility, and spread signals to generate deterministic ranges.

## Student Packaging

Important files for the evaluator setup:

- [`student/`](/home/student/guess-it-1/student): packaged runtime version of the project
- [`student/script.sh`](/home/student/guess-it-1/student/script.sh:1): student entrypoint used by the auditor
- [`script.sh`](/home/student/guess-it-1/script.sh:1): thin root wrapper that delegates to `./student/script.sh`

The `student/script.sh` runner builds the binary when needed and then executes it.

## Development

Run locally:

```bash
go run .
```

Run tests:

```bash
go test ./...
```

Run benchmarks:

```bash
go test -run '^$' -bench . ./internal/app ./internal/predictor
```

If your environment has a read-only default Go build cache, use a writable cache path:

```bash
env GOCACHE=/tmp/go-build-cache-guess-it-1 go test ./...
```

## Repository Layout

```text
guess-it-1/
├── README.md
├── docs/
├── guess-it-dockerized/
├── go.mod
├── main.go
├── script.sh
├── student/
│   ├── go.mod
│   ├── main.go
│   ├── script.sh
│   └── internal/
└── internal/
    ├── app/
    ├── fsm/
    ├── model/
    ├── parser/
    ├── predictor/
    └── stats/
```
