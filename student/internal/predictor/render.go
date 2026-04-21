package predictor

import (
	"fmt"
	"io"
)

// FormatRange converts a predicted range into the exact CLI output contract.
// Keeping formatting isolated makes both tests and rendering logic simpler.
func FormatRange(predicted Range) string {
	return fmt.Sprintf("%d %d", predicted.Lower, predicted.Upper)
}

// RenderRange writes one machine-parseable prediction line with newline termination.
// The trailing newline matters because the evaluator reads output line-by-line.
func RenderRange(w io.Writer, predicted Range) error {
	_, err := fmt.Fprintf(w, "%s\n", FormatRange(predicted))
	return err
}
