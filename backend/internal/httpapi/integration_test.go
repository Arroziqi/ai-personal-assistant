package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/ai"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/config"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/httpapi"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

// mockAI implements ai.Client — deterministic scripted responses (black-box AI mock).
type mockAI struct{}

func (mockAI) Organize(_ context.Context, text string) (*ai.Organized, error) {
	if strings.Contains(text, "sometime") {
		return &ai.Organized{Intent: "create_reminder", Confidence: 0.5, Title: "Reminder", Type: "reminder"}, nil
	}
	if strings.Contains(strings.ToLower(text), "create a task") {
		return &ai.Organized{Intent: "create_task", Confidence: 0.95, Title: "Update portfolio", Type: "task", Priority: "medium"}, nil
	}
	// "tomorrow" must follow the real clock: /reminders/upcoming compares with time.Now(),
	// so a fixed date here made this suite fail once that date had passed.
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	return &ai.Organized{Intent: "create_reminder", Confidence: 0.95, Title: "Call Budi", DueDate: tomorrow, DueTime: "10:00", Type: "reminder"}, nil
}

func (mockAI) Summarize(_ context.Context, _ string) (*ai.Summary, error) {
	return &ai.Summary{
		Summary:     "Meeting with Budi regarding portfolio. Proposal must be sent before Friday.",
		KeyPoints:   []string{"Meeting with Budi", "Proposal due before Friday"},
		ActionItems: []string{"Send proposal", "Update portfolio page", "Follow up invoice"},
	}, nil
}

func (mockAI) Extract(_ context.Context, content string) (*ai.Extracted, error) {
	if strings.Contains(content, "Budi") {
		return &ai.Extracted{ActionItems: []string{"Send proposal", "Update portfolio page", "Follow up invoice"}, People: []string{"Budi"}, Dates: []string{"Friday"}}, nil
	}
	return &ai.Extracted{ActionItems: []string{}, People: []string{}, Dates: []string{}}, nil
}

func (mockAI) Chat(_ context.Context, req ai.ChatRequest) (*ai.ChatReply, error) {
	if strings.Contains(strings.ToLower(req.Message), "tax report") {
		return &ai.ChatReply{Reply: "I don't have information about a tax report in your data."}, nil
	}
	return &ai.ChatReply{Reply: "I'll help with that."}, nil
}

var (
	base string
	ts   *httptest.Server
)

func TestMain(m *testing.M) {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		dbURL = "postgres://localhost:5432/aiassist_test?sslmode=disable"
	}
	ctx := context.Background()
	st, err := store.New(ctx, dbURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "integration db unavailable:", err)
		os.Exit(1)
	}
	if _, err := st.Exec(ctx, "TRUNCATE tasks, notes, users, telegram_link_tokens RESTART IDENTITY CASCADE"); err != nil {
		fmt.Fprintln(os.Stderr, "reset db:", err)
		os.Exit(1)
	}
	cfg := config.Load()
	cfg.JWTSecret = "test-secret"
	cfg.TelegramBotUsername = "ai_assist_test_bot"
	cfg.LinkTokenTTL = 10 * time.Minute

	ts = httptest.NewServer(httpapi.NewServer(st, cfg, mockAI{}).Routes())
	base = ts.URL + "/api/v1"
	code := m.Run()
	ts.Close()
	st.Close()
	os.Exit(code)
}

// ---------- helpers ----------

type tokenResp struct {
	AccessToken string `json:"accessToken"`
	User        struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
}

func do(method, path, token string, body any) (int, []byte) {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, base+path, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	var out bytes.Buffer
	out.ReadFrom(res.Body)
	return res.StatusCode, out.Bytes()
}

func register(t *testing.T, email string) (tokenResp, error) {
	t.Helper()
	status, body := do("POST", "/auth/register", "", map[string]string{
		"name": "E2E User", "email": email, "password": "ValidPassword123!",
	})
	if status != http.StatusOK {
		return tokenResp{}, fmt.Errorf("register status %d: %s", status, body)
	}
	var tr tokenResp
	if err := json.Unmarshal(body, &tr); err != nil {
		return tokenResp{}, err
	}
	return tr, nil
}

func login(t *testing.T, email string) (tokenResp, error) {
	t.Helper()
	status, body := do("POST", "/auth/login", "", map[string]string{
		"email": email, "password": "ValidPassword123!",
	})
	if status != http.StatusOK {
		return tokenResp{}, fmt.Errorf("login status %d: %s", status, body)
	}
	var tr tokenResp
	if err := json.Unmarshal(body, &tr); err != nil {
		return tokenResp{}, err
	}
	return tr, nil
}

// doAbs HTTP ke path absolut server (utk webhook di luar prefix /api/v1).
func doAbs(method, path string, body any) (int, []byte) {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, ts.URL+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	var out bytes.Buffer
	out.ReadFrom(res.Body)
	return res.StatusCode, out.Bytes()
}

// ---------- E2E-AUTH ----------

func TestAuthFlow(t *testing.T) {
	email := fmt.Sprintf("auth%d@example.test", os.Getpid())

	// E2E-AUTH-002: registration validation — no account on invalid data
	status, _ := do("POST", "/auth/register", "", map[string]string{"name": "", "email": "bad", "password": "x"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("E2E-AUTH-002 want 422, got %d", status)
	}

	// E2E-AUTH-001: register → authenticated w/ token
	tr, err := register(t, email)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if tr.AccessToken == "" || tr.User.Email != email {
		t.Fatalf("E2E-AUTH-001 bad register resp: %+v", tr)
	}

	// duplicate register → 409 (data integrity)
	status, _ = do("POST", "/auth/register", "", map[string]string{"name": "dup", "email": email, "password": "ValidPassword123!"})
	if status != http.StatusConflict {
		t.Fatalf("duplicate register want 409, got %d", status)
	}

	// E2E-AUTH-004: invalid login → 401, tetap unauthenticated
	status, _ = do("POST", "/auth/login", "", map[string]string{"email": email, "password": "wrongpass123!"})
	if status != http.StatusUnauthorized {
		t.Fatalf("E2E-AUTH-004 want 401, got %d", status)
	}

	// E2E-AUTH-003: valid login → authenticated, protected data reachable
	loginInfo, err := login(t, email)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	status, _ = do("GET", "/tasks", loginInfo.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("E2E-AUTH-003 protected access want 200, got %d", status)
	}

	// refresh session → token baru
	status, _ = do("POST", "/auth/refresh", loginInfo.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("refresh want 200, got %d", status)
	}

	// E2E-AUTH-006: logout → 204
	status, _ = do("POST", "/auth/logout", loginInfo.AccessToken, nil)
	if status != http.StatusNoContent {
		t.Fatalf("logout want 204, got %d", status)
	}
}

// E2E-AUTH-005: token (session) reusable lintas request utk data terproteksi.
func TestAuthSessionTokenReuse(t *testing.T) {
	tr, err := register(t, fmt.Sprintf("reuse%d@example.test", os.Getpid()))
	if err != nil {
		t.Fatal(err)
	}
	status, _ := do("GET", "/tasks", tr.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("E2E-AUTH-005 want 200, got %d", status)
	}
}

// ---------- E2E-SEC ----------

func TestSecurityIsolation(t *testing.T) {
	// E2E-SEC-001: protected data requires authentication
	status, _ := do("GET", "/tasks", "", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("E2E-SEC-001 want 401, got %d", status)
	}
	status, _ = do("GET", "/tasks", "not-a-real-token", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("E2E-SEC-001 invalid token want 401, got %d", status)
	}

	// E2E-SEC-002: user B cannot access user A's task
	ua, errA := register(t, fmt.Sprintf("seca%d@example.test", os.Getpid()))
	ub, errB := register(t, fmt.Sprintf("secb%d@example.test", os.Getpid()))
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	status, body := do("POST", "/tasks", ua.AccessToken, map[string]string{"title": "secret of A"})
	var task struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &task); err != nil || task.ID == "" {
		t.Fatalf("create task A failed: %s", body)
	}
	status, _ = do("GET", "/tasks/"+task.ID, ub.AccessToken, nil)
	if status != http.StatusNotFound {
		t.Fatalf("E2E-SEC-002 B accessing A's task want 404, got %d", status)
	}
}

// ---------- E2E-TASK ----------

func TestTaskCRUD(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("task%d@example.test", os.Getpid()))
	tok := tr.AccessToken

	// E2E-TASK-001: create task
	status, body := do("POST", "/tasks", tok, map[string]string{"title": "Prepare portfolio", "priority": "high"})
	if status != http.StatusCreated {
		t.Fatalf("E2E-TASK-001 create want 201, got %d: %s", status, body)
	}
	var task struct {
		ID string `json:"id"`
	}
	json.Unmarshal(body, &task)

	// validation: no title → 422
	status, _ = do("POST", "/tasks", tok, map[string]string{"priority": "high"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("E2E-TASK-001 validation want 422, got %d", status)
	}

	// E2E-TASK-002: view detail
	status, body = do("GET", "/tasks/"+task.ID, tok, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte("Prepare portfolio")) {
		t.Fatalf("E2E-TASK-002 detail failed: %d %s", status, body)
	}

	// E2E-TASK-003: edit title
	status, body = do("PATCH", "/tasks/"+task.ID, tok, map[string]string{"title": "Prepare portfolio v2"})
	if status != http.StatusOK || !bytes.Contains(body, []byte("v2")) {
		t.Fatalf("E2E-TASK-003 edit failed: %d %s", status, body)
	}

	// E2E-TASK-005: complete
	status, body = do("PATCH", "/tasks/"+task.ID, tok, map[string]string{"status": "completed"})
	if status != http.StatusOK || !bytes.Contains(body, []byte(`"completed"`)) {
		t.Fatalf("E2E-TASK-005 complete failed: %d %s", status, body)
	}

	// E2E-TASK-006: reopen (todo, tak completed)
	status, body = do("PATCH", "/tasks/"+task.ID, tok, map[string]string{"status": "todo"})
	if status != http.StatusOK || bytes.Contains(body, []byte(`"completed"`)) {
		t.Fatalf("E2E-TASK-006 reopen failed: %d %s", status, body)
	}

	// E2E-TASK-007: delete
	status, _ = do("DELETE", "/tasks/"+task.ID, tok, nil)
	if status != http.StatusNoContent {
		t.Fatalf("E2E-TASK-007 want 204, got %d", status)
	}

	// E2E-DATA-003: deleted not visible
	status, _ = do("GET", "/tasks/"+task.ID, tok, nil)
	if status != http.StatusNotFound {
		t.Fatalf("E2E-DATA-003 deleted want 404, got %d", status)
	}
}

// ---------- E2E-AI ----------

func TestAIOrganizeFlow(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("ai%d@example.test", os.Getpid()))
	tok := tr.AccessToken

	// E2E-CAPTURE-002: NL → structured output (mock ai deterministic)
	status, body := do("POST", "/ai/organize", tok, map[string]string{"text": "Call Budi tomorrow at 10 AM"})
	if status != http.StatusOK {
		t.Fatalf("organize want 200, got %d: %s", status, body)
	}
	var o ai.Organized
	if err := json.Unmarshal(body, &o); err != nil || o.Intent == "" {
		t.Fatalf("E2E-CAPTURE-002 structured invalid: %s", body)
	}

	// E2E-CAPTURE-004/005: low confidence → requiresConfirmation
	status, body = do("POST", "/ai/organize", tok, map[string]string{"text": "sometime next week"})
	if status != http.StatusOK {
		t.Fatalf("organize low-conf want 200, got %d", status)
	}
	json.Unmarshal(body, &o)
	if !o.RequiresConfirmation() {
		t.Fatal("E2E-CAPTURE-004 ambiguous should require confirmation")
	}

	// empty text → validation
	status, _ = do("POST", "/ai/organize", tok, map[string]string{"text": ""})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("organize empty want 422, got %d", status)
	}

	// unauthorized → 401
	status, _ = do("POST", "/ai/organize", "", map[string]string{"text": "x"})
	if status != http.StatusUnauthorized {
		t.Fatalf("organize unauth want 401, got %d", status)
	}
}

// E2E-AI-ERROR-001: AI service unavailable → 503, data utuh.
// Diliput di ai_handler_test.go (unit, tanpa DB).

// ---------- E2E-INBOX ----------

func TestInboxCaptureFlow(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("inbox%d@example.test", os.Getpid()))
	tok := tr.AccessToken

	// E2E-CAPTURE-001 / E2E-INBOX-001: text capture → inbox item unprocessed
	status, body := do("POST", "/inbox", tok, map[string]string{"content": "Buy a new MacBook charger", "source": "ios", "contentType": "text"})
	if status != http.StatusCreated {
		t.Fatalf("E2E-CAPTURE-001 create want 201, got %d: %s", status, body)
	}
	var item struct {
		ID               string `json:"id"`
		ProcessingStatus string `json:"processingStatus"`
	}
	json.Unmarshal(body, &item)
	if item.ProcessingStatus != "unprocessed" {
		t.Fatalf("capture should start unprocessed, got %q", item.ProcessingStatus)
	}

	// E2E-INBOX-001: list menampilkan capture
	status, body = do("GET", "/inbox", tok, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte("MacBook")) {
		t.Fatalf("E2E-INBOX-001 list failed: %d %s", status, body)
	}

	// E2E-INBOX-002: AI process capture → terstruktur + processed
	status, body = do("POST", "/inbox/"+item.ID+"/process", tok, nil)
	if status != http.StatusOK {
		t.Fatalf("E2E-INBOX-002 process want 200, got %d: %s", status, body)
	}
	if !bytes.Contains(body, []byte(`"processed"`)) || !bytes.Contains(body, []byte("Call Budi")) {
		t.Fatalf("E2E-INBOX-002 processed+aiResult missing: %s", body)
	}

	// item tak ditemukan → 404 (data integrity)
	status, _ = do("POST", "/inbox/nonexistent/process", tok, nil)
	if status != http.StatusNotFound {
		t.Fatalf("process missing item want 404, got %d", status)
	}

	// validation: no content → 422
	status, _ = do("POST", "/inbox", tok, map[string]string{"content": ""})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("inbox empty want 422, got %d", status)
	}

	// E2E-INBOX-004: delete inbox item
	status, _ = do("DELETE", "/inbox/"+item.ID, tok, nil)
	if status != http.StatusNoContent {
		t.Fatalf("E2E-INBOX-004 want 204, got %d", status)
	}
	// deleted tidak tampil (E2E-DATA-003-like)
	status, body = do("GET", "/inbox", tok, nil)
	if status != http.StatusOK || bytes.Contains(body, []byte("MacBook")) {
		t.Fatalf("deleted inbox item still visible: %d %s", status, body)
	}
}

// ---------- E2E-REMINDER ----------

func TestReminderCRUD(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("rem%d@example.test", os.Getpid()))
	tok := tr.AccessToken
	future := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)
	past := time.Now().UTC().Add(-48 * time.Hour).Format(time.RFC3339)

	// E2E-REMINDER-001: create reminder
	status, body := do("POST", "/reminders", tok, map[string]string{"title": "Call Budi", "remindAt": future})
	if status != http.StatusCreated {
		t.Fatalf("E2E-REMINDER-001 create want 201, got %d: %s", status, body)
	}
	var rem struct {
		ID string `json:"id"`
	}
	json.Unmarshal(body, &rem)

	// E2E-REMINDER-002: muncul di upcoming
	status, body = do("GET", "/reminders/upcoming", tok, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte("Call Budi")) {
		t.Fatalf("E2E-REMINDER-002 upcoming failed: %d %s", status, body)
	}

	// upcoming tidak memasukkan yg sudah lewat
	status, _ = do("POST", "/reminders", tok, map[string]string{"title": "old", "remindAt": past})
	if status != http.StatusCreated {
		t.Fatalf("create past reminder failed: %d", status)
	}
	status, body = do("GET", "/reminders/upcoming", tok, nil)
	if status != http.StatusOK || bytes.Contains(body, []byte(`"title":"old"`)) {
		t.Fatalf("upcoming should exclude past: %d %s", status, body)
	}

	// validation
	status, _ = do("POST", "/reminders", tok, map[string]string{"title": "no-time"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("reminder no time want 422, got %d", status)
	}
	status, _ = do("POST", "/reminders", tok, map[string]string{"title": "bad", "remindAt": "not-a-date"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("reminder bad date want 422, got %d", status)
	}

	// E2E-REMINDER-003: edit time
	newTime := time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339)
	status, body = do("PATCH", "/reminders/"+rem.ID, tok, map[string]string{"remindAt": newTime})
	if status != http.StatusOK || !bytes.Contains(body, []byte(newTime)) {
		t.Fatalf("E2E-REMINDER-003 edit time failed: %d %s", status, body)
	}

	// E2E-REMINDER-004: delete, tak tampil lagi (E2E-DATA-003-like)
	status, _ = do("DELETE", "/reminders/"+rem.ID, tok, nil)
	if status != http.StatusNoContent {
		t.Fatalf("E2E-REMINDER-004 want 204, got %d", status)
	}
	status, body = do("GET", "/reminders", tok, nil)
	if status != http.StatusOK || bytes.Contains(body, []byte(rem.ID)) {
		t.Fatalf("deleted reminder still present: %d %s", status, body)
	}
}

// ---------- E2E-NOTE ----------

func TestNoteCRUD(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("note%d@example.test", os.Getpid()))
	tok := tr.AccessToken

	// E2E-NOTE-001: create note
	status, body := do("POST", "/notes", tok, map[string]string{"title": "Client Meeting", "content": "Meeting with Budi regarding portfolio."})
	if status != http.StatusCreated {
		t.Fatalf("E2E-NOTE-001 want 201, got %d: %s", status, body)
	}
	var note struct {
		ID string `json:"id"`
	}
	json.Unmarshal(body, &note)

	// validation: content wajib
	status, _ = do("POST", "/notes", tok, map[string]string{"title": "x"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("note no content want 422, got %d", status)
	}

	// E2E-NOTE-002: edit content
	status, body = do("PATCH", "/notes/"+note.ID, tok, map[string]string{"content": "Meeting updated — proposal needs revision."})
	if status != http.StatusOK || !bytes.Contains(body, []byte("revision")) {
		t.Fatalf("E2E-NOTE-002 edit failed: %d %s", status, body)
	}

	// E2E-NOTE-004: AI generate title (konvensi: title kosong → PATCH hasil AI)
	status, body = do("PATCH", "/notes/"+note.ID, tok, map[string]string{"title": "Portfolio Meeting Notes"})
	if status != http.StatusOK || !bytes.Contains(body, []byte("Portfolio Meeting Notes")) {
		t.Fatalf("E2E-NOTE-004 title set failed: %d %s", status, body)
	}

	// E2E-NOTE-003: delete
	status, _ = do("DELETE", "/notes/"+note.ID, tok, nil)
	if status != http.StatusNoContent {
		t.Fatalf("E2E-NOTE-003 want 204, got %d", status)
	}
	status, _ = do("GET", "/notes/"+note.ID, tok, nil)
	if status != http.StatusNotFound {
		t.Fatalf("deleted note want 404, got %d", status)
	}
}

// ---------- E2E-AI-NOTE (summary/extract) + FLOW-003 ----------

func TestNoteAIFlow(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("aiflow%d@example.test", os.Getpid()))
	tok := tr.AccessToken
	noteContent := "Meeting with Budi. Need to send proposal before Friday. Update portfolio page. Follow up invoice."

	// E2E-AI-001: summarize
	status, body := do("POST", "/ai/summarize", tok, map[string]string{"content": noteContent})
	if status != http.StatusOK {
		t.Fatalf("E2E-AI-001 summarize want 200, got %d: %s", status, body)
	}
	if !bytes.Contains(body, []byte("summary")) {
		t.Fatalf("E2E-AI-001 missing summary: %s", body)
	}

	// E2E-AI-002: extract action items
	status, body = do("POST", "/ai/extract", tok, map[string]string{"content": noteContent})
	if status != http.StatusOK {
		t.Fatalf("E2E-AI-002 want 200, got %d", status)
	}
	var ex ai.Extracted
	json.Unmarshal(body, &ex)
	if len(ex.ActionItems) == 0 {
		t.Fatal("E2E-AI-002 no action items")
	}

	// E2E-AI-004: person Budi
	if !containsStr(ex.People, "Budi") {
		t.Fatalf("E2E-AI-004 person Budi missing: %+v", ex.People)
	}
	// E2E-AI-003: date Friday
	if !containsStr(ex.Dates, "Friday") && !containsStr(joinLower(ex.Dates), "friday") {
		t.Fatalf("E2E-AI-003 date Friday missing: %+v", ex.Dates)
	}

	// E2E-FLOW-003: convert action item → task
	action := ex.ActionItems[0]
	status, body = do("POST", "/tasks", tok, map[string]string{"title": action})
	if status != http.StatusCreated {
		t.Fatalf("E2E-FLOW-003 create task want 201, got %d", status)
	}
	var task struct {
		ID string `json:"id"`
	}
	json.Unmarshal(body, &task)
	status, _ = do("GET", "/tasks/"+task.ID, tok, nil)
	if status != http.StatusOK {
		t.Fatalf("E2E-FLOW-003 task not in list: %d", status)
	}
}

func containsStr(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func joinLower(s []string) []string {
	out := make([]string, len(s))
	for i, x := range s {
		out[i] = strings.ToLower(x)
	}
	return out
}

// ---------- E2E-ASSISTANT ----------

func TestAssistantChat(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("chat%d@example.test", os.Getpid()))
	tok := tr.AccessToken

	// E2E-ASSISTANT-001/003: chat → jawab + conversation tersimpan
	status, body := do("POST", "/ai/chat", tok, map[string]string{"message": "What should I focus on today?"})
	if status != http.StatusOK {
		t.Fatalf("E2E-ASSISTANT-003 want 200, got %d: %s", status, body)
	}
	var resp struct {
		Reply          string `json:"reply"`
		ConversationID string `json:"conversationId"`
	}
	json.Unmarshal(body, &resp)
	if resp.Reply == "" || resp.ConversationID == "" {
		t.Fatalf("E2E-ASSISTANT-001 bad response: %s", body)
	}

	// reuse conversation → tetap 200
	status, _ = do("POST", "/ai/chat", tok, map[string]string{"message": "and after that?", "conversationId": resp.ConversationID})
	if status != http.StatusOK {
		t.Fatalf("chat reuse conversation want 200, got %d", status)
	}

	// E2E-ASSISTANT-007 / E2E-AI-DATA-002: tak mengarang data (mock balas no-info utk tax report)
	status, body = do("POST", "/ai/chat", tok, map[string]string{"message": "When should I prepare my tax report?"})
	if status != http.StatusOK || !bytes.Contains(body, []byte("don't have information")) {
		t.Fatalf("E2E-ASSISTANT-007 no-fabrication failed: %d %s", status, body)
	}

	// conversations list
	status, body = do("GET", "/conversations", tok, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte(resp.ConversationID)) {
		t.Fatalf("conversations list want 200 + id, got %d %s", status, body)
	}

	// validation: empty message → 422
	status, _ = do("POST", "/ai/chat", tok, map[string]string{"message": ""})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("chat empty want 422, got %d", status)
	}

	// auth: unauthorized → 401
	status, _ = do("POST", "/ai/chat", "", map[string]string{"message": "hi"})
	if status != http.StatusUnauthorized {
		t.Fatalf("chat unauth want 401, got %d", status)
	}
}

// ---------- E2E-SEARCH ----------

func TestSearch(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("search%d@example.test", os.Getpid()))
	tok := tr.AccessToken

	// seed: task + note yang mengandung "portfolio"
	status, _ := do("POST", "/tasks", tok, map[string]string{"title": "Prepare portfolio"})
	if status != http.StatusCreated {
		t.Fatal("seed task failed")
	}
	status, _ = do("POST", "/notes", tok, map[string]string{"title": "Client portfolio meeting", "content": "Meeting with Budi."})
	if status != http.StatusCreated {
		t.Fatal("seed note failed")
	}

	// E2E-SEARCH-001: task muncul saat search "portfolio"
	status, body := do("GET", "/search?q=portfolio", tok, nil)
	if status != http.StatusOK {
		t.Fatalf("E2E-SEARCH want 200, got %d", status)
	}
	var res struct {
		Tasks     []json.RawMessage `json:"tasks"`
		Notes     []json.RawMessage `json:"notes"`
		Reminders []json.RawMessage `json:"reminders"`
	}
	json.Unmarshal(body, &res)
	if len(res.Tasks) != 1 || !bytes.Contains(body, []byte("Prepare portfolio")) {
		t.Fatalf("E2E-SEARCH-001 task not found: %s", body)
	}
	// E2E-SEARCH-002: note muncul
	if len(res.Notes) != 1 || !bytes.Contains(body, []byte("Client portfolio meeting")) {
		t.Fatalf("E2E-SEARCH-002 note not found: %s", body)
	}

	// E2E-SEARCH-003: keyword tak ada → semua kosong (empty state)
	_, body = do("GET", "/search?q=zzqqxxyy", tok, nil)
	json.Unmarshal(body, &res)
	if len(res.Tasks) != 0 || len(res.Notes) != 0 || len(res.Reminders) != 0 {
		t.Fatalf("E2E-SEARCH-003 expected empty, got %s", body)
	}

	// auth
	status, _ = do("GET", "/search?q=portfolio", "", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("search unauth want 401, got %d", status)
	}
}

// ---------- E2E-SETTINGS / INTEGRATIONS ----------

func TestSettingsIntegrations(t *testing.T) {
	tr, _ := register(t, fmt.Sprintf("sett%d@example.test", os.Getpid()))
	tok := tr.AccessToken

	// GET → telegram disconnected (default)
	status, body := do("GET", "/integrations", tok, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte("telegram")) {
		t.Fatalf("GET integrations want telegram, got %d %s", status, body)
	}

	// PATCH connect (E2E-TELEGRAM-001 style, E2E-SETTINGS-003)
	status, body = do("PATCH", "/integrations/telegram", tok, map[string]string{"status": "connected", "externalAccountId": "tg-123"})
	if status != http.StatusOK || !bytes.Contains(body, []byte(`"connected"`)) {
		t.Fatalf("connect telegram want connected, got %d %s", status, body)
	}

	// GET → connected terlihat
	status, body = do("GET", "/integrations", tok, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte(`"connected"`)) {
		t.Fatalf("E2E-SETTINGS-003 status not shown: %d %s", status, body)
	}

	// PATCH disconnect (E2E-TELEGRAM-002)
	status, body = do("PATCH", "/integrations/telegram", tok, map[string]string{"status": "disconnected"})
	if status != http.StatusOK || !bytes.Contains(body, []byte(`"disconnected"`)) {
		t.Fatalf("disconnect telegram want disconnected, got %d %s", status, body)
	}

	// invalid status -> 422
	status, _ = do("PATCH", "/integrations/telegram", tok, map[string]string{"status": "bogus"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("bogus status want 422, got %d", status)
	}

	// auth -> 401
	status, _ = do("GET", "/integrations", "", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("integrations unauth want 401, got %d", status)
	}
}

// ---------- E2E-TELEGRAM ----------

func TestTelegramWebhook(t *testing.T) {
	// Dua user terhubung Telegram dgn externalAccountId numerik (chat id)
	ua, _ := register(t, fmt.Sprintf("tga%d@example.test", os.Getpid()))
	ub, _ := register(t, fmt.Sprintf("tgb%d@example.test", os.Getpid()))
	status, body := do("PATCH", "/integrations/telegram", ua.AccessToken, map[string]string{"status": "connected", "externalAccountId": "111001"})
	if status != http.StatusOK {
		t.Fatalf("connect telegram user A: %d %s", status, body)
	}
	do("PATCH", "/integrations/telegram", ub.AccessToken, map[string]string{"status": "connected", "externalAccountId": "111002"})

	// E2E-TELEGRAM-003: reminder via Telegram → dibuat utk user A
	status, _ = doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{"chat": map[string]int64{"id": 111001}, "from": map[string]int64{"id": 111001}, "text": "Remind me tomorrow to call Budi"},
	})
	if status != http.StatusOK {
		t.Fatalf("E2E-TELEGRAM-003 webhook want 200, got %d", status)
	}
	status, body = do("GET", "/reminders/upcoming", ua.AccessToken, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte("Call Budi")) {
		t.Fatalf("E2E-TELEGRAM-003 reminder not created: %d %s", status, body)
	}

	// E2E-TELEGRAM-005: task via Telegram → muncul di workspace user A (iOS = list tasks)
	doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{"chat": map[string]int64{"id": 111001}, "from": map[string]int64{"id": 111001}, "text": "create a task to update my portfolio"},
	})
	status, body = do("GET", "/tasks", ua.AccessToken, nil)
	if status != http.StatusOK || !bytes.Contains(body, []byte("Update portfolio")) {
		t.Fatalf("E2E-TELEGRAM-005 task not in list: %d %s", status, body)
	}

	// E2E-TELEGRAM-007: unauthorized sender (tak terhubung) → 200 tapi tanpa data baru
	status, _ = doAbs("POST", "/webhooks/telegram", map[string]any{
		"message": map[string]any{"chat": map[string]int64{"id": 999}, "from": map[string]int64{"id": 999000}, "text": "create a task to hack"},
	})
	if status != http.StatusOK {
		t.Fatalf("E2E-TELEGRAM-007 want 200 ack, got %d", status)
	}
	status, body = do("GET", "/tasks", ua.AccessToken, nil)
	if status != http.StatusOK || bytes.Contains(body, []byte("hack")) {
		t.Fatalf("E2E-TELEGRAM-007 unauthorized modified data: %d %s", status, body)
	}
}

// ---------- CORS (web client) ----------

func TestCORS(t *testing.T) {
	req, _ := http.NewRequest(http.MethodOptions, base+"/auth/login", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("CORS preflight want 204, got %d", res.StatusCode)
	}
	if res.Header.Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("CORS missing allow-origin")
	}
}
