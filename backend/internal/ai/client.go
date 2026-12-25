// Package ai menyediakan abstraction AI provider.
// Sekarang mendukung 9router (OpenAI-compatible) sebagai primary,
// dengan Google Gemini sebagai fallback otomatis.
package ai

import (
	"context"
	"fmt"
	"strings"
	"time"
)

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
	Intent     string  `json:"intent"`
	Confidence float64 `json:"confidence"`
	Title      string  `json:"title"`
	DueDate    string  `json:"dueDate,omitempty"`
	DueTime    string  `json:"dueTime,omitempty"`
	Priority   string  `json:"priority,omitempty"`
	Type       string  `json:"type,omitempty"` // task | reminder | note | event
}

// RequiresConfirmation menentukan apakah hasil ambigu/belum yakin (SRS 20).
func (o *Organized) RequiresConfirmation() bool {
	return o.Confidence < 0.8
}

// Prompts shared by all providers (Gemini, 9router, future).
const (
	organizePrompt = `You are a personal assistant. Convert the user's message into
structured JSON. Only use information present in the message — never invent dates,
times, or details. Resolve relative dates ("tomorrow", "on Friday") against the
current time given below. Output this JSON shape:
{
  "intent": "create_task" | "create_reminder" | "create_note" | "create_event" | "answer" | "other",
  "confidence": <0..1>,
  "title": "<short title>",
  "type": "task" | "reminder" | "note" | "event",
  "dueDate": "<YYYY-MM-DD if stated or relative to now, otherwise omit>",
  "dueTime": "<HH:MM 24h if explicit, otherwise omit>",
  "priority": "low" | "medium" | "high" | "urgent"
}
If a required detail (like a date/time for a reminder) is missing or ambiguous,
set confidence below 0.8 so the user can confirm.
Use intent "answer" when the user asks a question instead of adding something.
`

	summarizePrompt = `Summarize the following content. Return ONLY JSON:
{
  "summary": "<1-3 sentence summary>",
  "keyPoints": ["<bullet point>", "..."],
  "actionItems": ["<action derived strictly from content>", "..."]
}
Only include action items actually implied by the content; never fabricate.
Content: `

	extractPrompt = `Extract structured entities from the content. Return ONLY JSON:
{
  "actionItems": ["<action>", "..."],
  "people": ["<person name>", "..."],
  "dates": ["<date reference as written>", "..."]
}
Only include entities explicitly present. Never invent.
Content: `

	chatPrompt = `You are the user's personal assistant. Answer the user's question using ONLY
the provided user context. This context lists real tasks, notes, reminders, and
data belonging to the user.

CRITICAL RULES:
- Never claim that a task, note, reminder, or fact exists unless it is present in the provided context.
- If info is not in context, say you don't have that information. Do NOT fabricate.
- You can only read this data. If asked to add or change something, say so and suggest Quick Capture. Never claim that you did it.
- Keep answers concise and useful.

User context:
{PREFIX context}
Conversation history (most recent last):
{HISTORY}
User question: {MESSAGE}

Return ONLY JSON: {"reply": "<your answer>"}`
)

// buildOrganizePrompt gives the model the current time; without it, relative
// dates such as "tomorrow" could only be guessed.
func buildOrganizePrompt(text string, now time.Time) string {
	return fmt.Sprintf("%sCurrent time: %s (%s)\nMessage: %s",
		organizePrompt, now.Format("Monday 2006-01-02 15:04"), now.Location(), text)
}

// historyString renders chat history as plain text for prompt templating.
func historyString(h []ChatMessage) string {
	if len(h) == 0 {
		return "(none)"
	}
	var sb strings.Builder
	for _, m := range h {
		sb.WriteString(m.Role + ": " + m.Text + "\n")
	}
	return sb.String()
}
