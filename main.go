package main

import (
	"os"

	"guess-it-1/internal/app"
)

func main() {
	// Keep main intentionally tiny: delegate all validation and workflow logic to app.Run.
	os.Exit(app.Run(os.Args[1:]))
}
