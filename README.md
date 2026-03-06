# math-skills

`math-skills` is a Go CLI that reads numbers from a text file and computes:
- Average
- Median
- Variance (population, denominator `n`)
- Standard Deviation (population)

The printed results are rounded to the nearest integer.
Rounding uses `math.Round` behavior.

The implementation follows:
- TDD (tests-first workflow)
- FSM architecture for CLI execution flow

## Features

- File-based input via CLI argument: `go run main.go data.txt`
- Whitespace parsing (spaces, tabs, and new lines are all supported)
- Deterministic FSM state transitions
- Clear error messages with non-zero exit on invalid input
- Unit/integration tests for parser, stats, FSM transitions, and app flow

## Requirements

- Go installed (`go 1.25.6` as declared in `go.mod`)

## Usage

1. Create a data file (example `data.txt`):

```txt
1
2
3
4
```

2. Run the program:

```bash
go run main.go data.txt
```

Example output:

```txt
Average: 3
Median: 3
Variance: 1
Standard Deviation: 1
```

## Input Format

- Pass exactly one argument: the input file path.
- File content must be numeric tokens separated by whitespace.
- Valid example:

```txt
10 
20
30
40.5
```

- Invalid token example: `abc`

## Error Handling

The program returns a non-zero exit code for:
- Missing file argument
- Unreadable/non-existent file
- Non-numeric values in file
- Empty file or file with no valid numeric values

Current error text examples:
- `error: expected exactly one argument: input file path`
- `error: file not found: "does-not-exist.txt"`
- `error: permission denied reading file: "data.txt"`
- `error: invalid numeric token at position 3: "abc"`
- `error: input file has no numeric values`

## FSM Flow

Execution states:
- `Start`
- `LoadFile`
- `ParseNumbers`
- `ValidateData`
- `ComputeStats`
- `RenderOutput`
- `Done`

Error path:
- Any failure transitions to `Error`, prints the message, and exits non-zero.

## Run Tests

```bash
go test ./...
```

## Project Structure

```text
math-skills/
├── README.md
├── data.txt
├── docs/
│   ├── PRD.md
│   ├── ai-log.md
│   └── tasks/
│       ├── TASK-01-foundation-and-fsm.md
│       ├── TASK-02-parser-and-validation.md
│       ├── TASK-03-statistics-engine.md
│       ├── TASK-04-cli-integration-and-output.md
│       └── TASK-05-testing-and-polish.md
├── go.mod
├── main.go
└── internal/
    ├── app/
    │   ├── app.go
    │   └── app_test.go
    ├── fsm/
    │   ├── fsm.go
    │   └── fsm_test.go
    ├── parser/
    │   ├── parser.go
    │   └── parser_test.go
    └── stats/
        ├── stats.go
        └── stats_test.go
```

## Key Files

- `main.go`: CLI entrypoint
- `internal/app/app.go`: FSM-driven orchestration and command execution
- `internal/fsm/fsm.go`: state model and transition rules
- `internal/parser/parser.go`: file token parsing to numbers
- `internal/stats/stats.go`: statistics calculations
- `docs/PRD.md`: product requirements and milestones
