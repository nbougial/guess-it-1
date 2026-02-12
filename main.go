package main

import (
	"os"

	"mathskills/internal/app"
)

func main() {
	// Delegate CLI execution to the app package so behavior is testable.
	os.Exit(app.Run(os.Args, os.Stdout, os.Stderr, nil))
}
