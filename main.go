package main

import (
	"os"

	"guess-it-1/internal/app"
)

func main() {
	// Keep main intentionally tiny.
	// All CLI validation, stdin handling, prediction flow, and exit-code decisions
	// live in internal/app so this entrypoint stays easy to reason about.
	os.Exit(app.Run(os.Args[1:]))
}
