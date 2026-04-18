package predictor

import (
	"fmt"
	"io"
)

// FormatRange converts a predicted range into the exact CLI output contract.
func FormatRange(predicted Range) string {
	return fmt.Sprintf("%d %d", predicted.Lower, predicted.Upper)
}

// RenderRange writes one machine-parseable prediction line with newline termination.
func RenderRange(w io.Writer, predicted Range) error {
	_, err := fmt.Fprintf(w, "%s\n", FormatRange(predicted))
	return err
}
