// Package ai menyediakan abstraction AI provider (ADR-006: Google Gemini).
// Interface memungkinkan test mock deterministik (E2E-PRINCIPLE-004) &
// pertukaran provider tanpa mengubah consumer.
package ai

import "context"

// Client interface yang dipakai service layer.
type Client interface {
	// Organize mengubah text bebas menjadi structured intent (SRS 7.5, 19).
	Organize(ctx context.Context, text string) (*Organized, error)
	// Summarize menghasilkan ringkasan + poin kunci + action items (SRS 7.9).
	Summarize(ctx context.Context, content string) (*Summary, error)
	// Extract menarik entity: action items, people, dates (SRS 7.8, 7.11).
	Extract(ctx context.Context, content string) (*Extracted, error)
	// Chat menjawab berbasis konteks user nyata, tidak mencipta data (SRS 7.10, E2E-ASSISTANT-007).
	Chat(ctx context.Context, req ChatRequest) (*ChatReply, error)
}

// ChatMessage riwayat percakapan.
type ChatMessage struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

// ChatRequest berisi pesan user + konteks data user (tasks/notes/reminders) + riwayat.
type ChatRequest struct {
	Message string        `json:"message"`
	Context string        `json:"context"`
	History []ChatMessage `json:"history"`
}

// ChatReply jawaban assistant.
type ChatReply struct {
	Reply string `json:"reply"`
}

// Summary hasil AI summarization (SRS 7.9, E2E-AI-001/002).
type Summary struct {
	Summary     string   `json:"summary"`
	KeyPoints   []string `json:"keyPoints"`
	ActionItems []string `json:"actionItems"`
}

// Extracted hasil AI extraction (SRS 7.8, E2E-AI-003/004).
type Extracted struct {
	ActionItems []string `json:"actionItems"`
	People      []string `json:"people"`
	Dates       []string `json:"dates"`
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
