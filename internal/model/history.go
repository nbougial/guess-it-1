package model

// History stores observed numeric values in arrival order.
// The predictor reads from this model to derive features such as the latest
// value, recent windows, and summary statistics.
type History struct {
	values  []float64
	maxSize int
}

// NewHistory creates an empty history model.
func NewHistory() *History {
	return &History{
		values: []float64{},
	}
}

// NewHistoryWithLimit creates a history model with an optional rolling size cap.
func NewHistoryWithLimit(maxSize int) *History {
	return &History{
		values:  []float64{},
		maxSize: maxSize,
	}
}

// Append records one new observed value at the end of history.
func (h *History) Append(value float64) {
	h.values = append(h.values, value)
	if h.maxSize > 0 && len(h.values) > h.maxSize {
		// Drop the oldest values once the rolling cap is exceeded so memory use
		// stays bounded for very large or long-lived input streams.
		overflow := len(h.values) - h.maxSize
		h.values = append([]float64(nil), h.values[overflow:]...)
	}
}

// Len returns the number of observed values currently stored.
func (h *History) Len() int {
	return len(h.values)
}

// Values returns a copy of the full history so callers cannot mutate the
// internal slice stored by the model.
func (h *History) Values() []float64 {
	return append([]float64(nil), h.values...)
}

// Recent returns up to the last n observed values in arrival order.
// This is the main way the predictor asks for a rolling window without having
// to understand how the history is stored internally.
func (h *History) Recent(n int) []float64 {
	if n <= 0 || len(h.values) == 0 {
		return []float64{}
	}

	if n >= len(h.values) {
		return h.Values()
	}

	start := len(h.values) - n
	return append([]float64(nil), h.values[start:]...)
}

// MaxSize returns the configured rolling cap, or zero when history is unbounded.
func (h *History) MaxSize() int {
	return h.maxSize
}

// Last returns the most recent value and whether one exists.
// The boolean avoids forcing callers to rely on sentinel numeric values.
func (h *History) Last() (float64, bool) {
	if len(h.values) == 0 {
		return 0, false
	}

	return h.values[len(h.values)-1], true
}
