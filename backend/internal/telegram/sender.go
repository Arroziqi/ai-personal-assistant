// Package telegram menyediakan abstraksi pengirim pesan Telegram (SRS 7.20).
// Test dapat meng-inject fake sender (deterministik, E2E black-box).
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// Sender abstraction untuk mengirim balasan ke Telegram.
type Sender interface {
	SendMessage(ctx context.Context, chatID int64, text string) error
}

// NoopSender tidak mengirim apa pun (dipakai saat bot token kosong / test).
type NoopSender struct{}

func (NoopSender) SendMessage(_ context.Context, _ int64, _ string) error { return nil }

// Telegram mengirim pesan via Bot API.
type Telegram struct {
	token   string
	baseURL string
	http    *http.Client
}

func New(token string) *Telegram {
	return &Telegram{token: token, baseURL: "https://api.telegram.org", http: &http.Client{Timeout: 10 * time.Second}}
}

type sendReq struct {
	ChatID int64  `json:"chat_id"`
	Text   string `json:"text"`
}

func (t *Telegram) SendMessage(ctx context.Context, chatID int64, text string) error {
	if t.token == "" {
		return nil
	}
	body, _ := json.Marshal(sendReq{ChatID: chatID, Text: text})
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", t.baseURL, t.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.http.Do(req)
	if err != nil {
		// *url.Error prints the URL, which contains the bot token.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("telegram send: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(apiErr)
		return apiErr
	}
	return nil
}

// APIError is an error response from the Bot API.
type APIError struct {
	StatusCode  int    `json:"-"`
	Description string `json:"description"`
	Parameters  struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("telegram send %d: %s", e.StatusCode, e.Description)
}

// Outcome says what a failed send means for the recipient.
type Outcome int

const (
	// Unknown: the request may have reached Telegram, so sending again could duplicate it.
	Unknown Outcome = iota
	// NotSent: the message certainly did not go out and may be retried.
	NotSent
	// Rejected: Telegram will never accept it (bot blocked, chat not found).
	Rejected
)

// Classify maps a SendMessage error to an Outcome and the minimum wait before a
// retry. The Bot API has no idempotency key, so timeouts and 5xx stay Unknown.
func Classify(err error) (Outcome, time.Duration) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.StatusCode == http.StatusBadRequest, apiErr.StatusCode == http.StatusForbidden:
			return Rejected, 0
		case apiErr.StatusCode >= 400 && apiErr.StatusCode < 500:
			return NotSent, time.Duration(apiErr.Parameters.RetryAfter) * time.Second
		}
		return Unknown, 0
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return NotSent, 0
	}
	return Unknown, 0
}
