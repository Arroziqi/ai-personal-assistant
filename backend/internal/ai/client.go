// Package ai menyediakan abstraction AI provider (ADR-006: Google Gemini).
// Interface memungkinkan test mock deterministik (E2E-PRINCIPLE-004) &
// pertukaran provider tanpa mengubah consumer.
package ai

import "context"

// Client interface yang dipakai service layer.
type Client interface {
	// Organize mengubah text bebas menjadi structured intent (SRS 7.5, 19).
	Organize(ctx context.Context, text string) (*Organized, error)
}

// Organized hasil interpretasi struktur minimum (Constitution 17, SRS 19).
type Organized struct {
	Intent   string   `json:"intent"`
	Confidence float64 `json:"confidence"`
	Title    string   `json:"title"`
	DueDate  string   `json:"dueDate,omitempty"`
	DueTime  string   `json:"dueTime,omitempty"`
	Priority string   `json:"priority,omitempty"`
	Type     string   `json:"type,omitempty"` // task | reminder | note | event
}

// RequiresConfirmation menentukan apakah hasil ambigu/belum yakin (SRS 20).
func (o *Organized) RequiresConfirmation() bool {
	return o.Confidence < 0.8
}
