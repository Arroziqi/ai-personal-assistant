package httpapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
)

// Test Telegram link flow: start → /start <token> webhook → complete + bound.
// (E2E-TELEGRAM-001 happy path via deep-link token, tambahan di luar frozen suite.)
func TestTelegramLinkFlow(t *testing.T) {
	tr, err := register(t, fmt.Sprintf("tglink%d@example.test", os.Getpid()))
	if err != nil {
		t.Fatal(err)
	}
	tok := tr.AccessToken

	// 1. start → dapat deep-link + token
	status, body := do("GET", "/integrations/telegram/start", tok, nil)
	if status != http.StatusOK {
		t.Fatalf("start want 200, got %d: %s", status, body)
	}
	var start struct {
		Token    string `json:"token"`
		DeepLink string `json:"deepLink"`
		Bot      string `json:"bot"`
	}
	if err := json.Unmarshal(body, &start); err != nil {
		t.Fatalf("decode start: %v body=%s", err, body)
	}
	if start.Token == "" || start.DeepLink == "" || start.Bot != "ai_assist_test_bot" {
		t.Fatalf("start payload incomplete: %+v", start)
	}
	if !bytes.Contains([]byte(start.DeepLink), []byte("?start="+start.Token)) {
		t.Fatalf("deep-link should embed token: %s", start.DeepLink)
	}

	// 2. user belum connected sebelum /start
	status, body = do("GET", "/integrations", tok, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte(`"disconnected"`)) {
		t.Fatalf("integration should be disconnected before /start: %d %s", status, body)
	}

	// 3. webhook terima /start <token> → bind from.id
	status, _ = doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{
			"chat": map[string]int64{"id": 555001},
			"from": map[string]int64{"id": 555001},
			"text": "/start " + start.Token,
		},
	})
	if status != http.StatusOK {
		t.Fatalf("webhook /start want 200, got %d", status)
	}

	// 4. integration sekarang connected dgn externalAccountId
	status, body = do("GET", "/integrations", tok, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte(`"connected"`)) ||
		!bytes.Contains(body, []byte(`"externalAccountId":"555001"`)) {
		t.Fatalf("integration should be bound to 555001: %d %s", status, body)
	}

	// 5. /start ulang dengan token sama → token sudah consumed, no-op (idempotent)
	status, _ = doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{
			"chat": map[string]int64{"id": 555001},
			"from": map[string]int64{"id": 555001},
			"text": "/start " + start.Token,
		},
	})
	if status != http.StatusOK {
		t.Fatalf("webhook /start replay want 200, got %d", status)
	}
}

// /start tanpa token = no-op (tidak bind, tidak error)
func TestTelegramStartEmptyToken(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("tgempty%d@example.test", os.Getpid()))
	status, _ := doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{
			"chat": map[string]int64{"id": 666001},
			"from": map[string]int64{"id": 666001},
			"text": "/start",
		},
	})
	if status != http.StatusOK {
		t.Fatalf("empty /start want 200, got %d", status)
	}
	// user A tidak ter-bind
	status, body := do("GET", "/integrations", tr.AccessToken, nil)
	if status != http.StatusOK || bytes.Contains(body, []byte(`"externalAccountId":"666001"`)) {
		t.Fatalf("empty /start should not bind: %d %s", status, body)
	}
}

// /start <bogus> → tidak bind, integration tetap disconnected
func TestTelegramStartInvalidToken(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("tgbogus%d@example.test", os.Getpid()))
	status, _ := doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{
			"chat": map[string]int64{"id": 777001},
			"from": map[string]int64{"id": 777001},
			"text": "/start abc-not-a-real-token",
		},
	})
	if status != http.StatusOK {
		t.Fatalf("invalid /start want 200, got %d", status)
	}
	status, body := do("GET", "/integrations", tr.AccessToken, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte(`"disconnected"`)) {
		t.Fatalf("invalid token should leave disconnected: %d %s", status, body)
	}
}

// akun ganti: from.id yang sama di-claim user lain → 409
func TestTelegramStartAccountAlreadyLinked(t *testing.T) {
	ua, _ := register(t, fmt.Sprintf("tga2a%d@example.test", os.Getpid()))
	ub, _ := register(t, fmt.Sprintf("tga2b%d@example.test", os.Getpid()))

	// UA start + bind ke from 888001 via /start
	status, body := do("GET", "/integrations/telegram/start", ua.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("ua start: %d %s", status, body)
	}
	var start struct {
		Token string `json:"token"`
	}
	json.Unmarshal(body, &start)
	doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{
			"chat": map[string]int64{"id": 888001}, "from": map[string]int64{"id": 888001},
			"text": "/start " + start.Token,
		},
	})

	// UB coba start + bind ke from 888001 yang sama
	status, body = do("GET", "/integrations/telegram/start", ub.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("ub start: %d %s", status, body)
	}
	var start2 struct {
		Token string `json:"token"`
	}
	json.Unmarshal(body, &start2)
	status, body = doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{
			"chat": map[string]int64{"id": 888001}, "from": map[string]int64{"id": 888001},
			"text": "/start " + start2.Token,
		},
	})
	if status != http.StatusOK {
		t.Fatalf("ub /start want 200, got %d %s", status, body)
	}
	// UB tidak boleh ter-bind ke 888001 (masih milik UA)
	status, body = do("GET", "/integrations", ub.AccessToken, nil)
	if status != http.StatusOK || bytes.Contains(body, []byte(`"externalAccountId":"888001"`)) {
		t.Fatalf("ub should NOT be bound to 888001: %d %s", status, body)
	}
	// UA tetap bound
	status, body = do("GET", "/integrations", ua.AccessToken, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte(`"externalAccountId":"888001"`)) {
		t.Fatalf("ua should still be bound: %d %s", status, body)
	}
}

// /start endpoint butuh auth
func TestTelegramStartUnauthorized(t *testing.T) {
	status, _ := do("GET", "/integrations/telegram/start", "", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("unauth start want 401, got %d", status)
	}
}

// /complete endpoint validation
func TestTelegramCompleteValidation(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("tgcomp%d@example.test", os.Getpid()))

	// missing fields → 422
	status, _ := do("POST", "/integrations/telegram/complete", tr.AccessToken, map[string]string{"token": ""})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("complete empty fields want 422, got %d", status)
	}

	// bogus token → 410
	status, _ = do("POST", "/integrations/telegram/complete", tr.AccessToken,
		map[string]string{"token": "never-issued", "fromId": "12345"})
	if status != http.StatusGone {
		t.Fatalf("complete bogus token want 410, got %d", status)
	}
}
