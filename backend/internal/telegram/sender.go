// Package telegram menyediakan abstraksi pengirim pesan Telegram (SRS 7.20).
// Test dapat meng-inject fake sender (deterministik, E2E black-box).
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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
	token string
	http  *http.Client
}

func New(token string) *Telegram {
	return &Telegram{token: token, http: &http.Client{Timeout: 10 * time.Second}}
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
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var buf bytes.Buffer
		buf.ReadFrom(resp.Body)
		return fmt.Errorf("telegram send %d: %s", resp.StatusCode, buf.String())
	}
	return nil
}
