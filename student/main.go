package main

import (
	"os"

	"mathskills/internal/app"
)

func main() {
	// Keep main intentionally tiny: delegate all validation and workflow logic to app.Run.
	os.Exit(app.Run(os.Args[1:]))
}
