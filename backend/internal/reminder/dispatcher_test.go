package reminder

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/telegram"
)

// The clock of the E2E contract, section 5: 2026-09-01 09:00 Asia/Jakarta.
var (
	jakarta = time.FixedZone("Asia/Jakarta", 7*60*60)
	nine    = time.Date(2026, 9, 1, 9, 0, 0, 0, jakarta)
	ten     = nine.Add(time.Hour)
)

type fakeSender struct {
	mu    sync.Mutex
	texts []string
	chats []int64
	err   error
	hook  func()
}

func (f *fakeSender) SendMessage(_ context.Context, chatID int64, text string) error {
	if f.hook != nil {
		f.hook()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.texts = append(f.texts, text)
	f.chats = append(f.chats, chatID)
	return f.err
}

func (f *fakeSender) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.texts)
}

// openStore connects to a schema of its own: other packages truncate the public
// tables while these tests run.
func openStore(t *testing.T) *store.Postgres {
	t.Helper()
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		dbURL = "postgres://localhost:5432/aiassist_test?sslmode=disable"
	}
	sep := "?"
	if strings.Contains(dbURL, "?") {
		sep = "&"
	}
	st, err := store.New(context.Background(), dbURL+sep+"search_path=reminder_test")
	if err != nil {
		t.Fatalf("database: %v", err)
	}
	t.Cleanup(st.Close)
	return st
}

func TestMain(m *testing.M) {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		dbURL = "postgres://localhost:5432/aiassist_test?sslmode=disable"
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, dbURL)
	if err == nil {
		_, err = admin.Exec(ctx, "DROP SCHEMA IF EXISTS reminder_test CASCADE; CREATE SCHEMA reminder_test")
		_ = admin.Close(ctx)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "reminder test database:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// newUser resets the data and returns a user whose Telegram was linked with /start.
func newUser(t *testing.T, st *store.Postgres) string {
	t.Helper()
	ctx := context.Background()
	exec(t, st, "TRUNCATE users CASCADE")
	exec(t, st, "INSERT INTO users (id, name, email, password_hash) VALUES ('u1', 'Test', 'e2e-user@example.test', 'x')")
	if _, err := st.LinkTelegramFromBot(ctx, "u1", "555001"); err != nil {
		t.Fatal(err)
	}
	return "u1"
}

func exec(t *testing.T, st *store.Postgres, sql string) {
	t.Helper()
	if _, err := st.Exec(context.Background(), sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func addReminder(t *testing.T, st *store.Postgres, uid, id string, at time.Time) {
	t.Helper()
	err := st.CreateReminder(context.Background(), &domain.Reminder{
		ID: id, UserID: uid, Title: "Call Budi", RemindAt: at.Format(time.RFC3339),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func dispatcherAt(st *store.Postgres, s telegram.Sender, at time.Time) *Dispatcher {
	d := NewDispatcher(st, s, jakarta)
	d.now = func() time.Time { return at }
	return d
}

func tick(t *testing.T, d *Dispatcher) {
	t.Helper()
	if err := d.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func wantStatus(t *testing.T, st *store.Postgres, id, status string) {
	t.Helper()
	n, err := st.Exec(context.Background(),
		fmt.Sprintf("UPDATE reminders SET id=id WHERE id='%s' AND delivery_status='%s'", id, status))
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("reminder %s: want delivery_status %q", id, status)
	}
}

// E2E-NOTIFICATION-002: create at 09:00 for 10:00, advance the clock, get notified.
func TestDeliversWhenDue(t *testing.T) {
	st := openStore(t)
	addReminder(t, st, newUser(t, st), "r1", ten)
	sender := &fakeSender{}

	tick(t, dispatcherAt(st, sender, nine))
	if sender.count() != 0 {
		t.Fatal("sent before the reminder was due")
	}
	tick(t, dispatcherAt(st, sender, ten))
	if sender.count() != 1 || sender.chats[0] != 555001 {
		t.Fatalf("want one message to 555001, got %v %v", sender.chats, sender.texts)
	}
	if !strings.Contains(sender.texts[0], "Call Budi") || !strings.Contains(sender.texts[0], "10:00") {
		t.Fatalf("message must name the reminder and its local time: %q", sender.texts[0])
	}
	wantStatus(t, st, "r1", "sent")
}

// A due reminder survives downtime, and a restart does not send it again.
func TestRestart(t *testing.T) {
	first := openStore(t)
	addReminder(t, first, newUser(t, first), "r1", ten)
	first.Close() // process stops before the reminder is due

	sender := &fakeSender{}
	tick(t, dispatcherAt(openStore(t), sender, ten.Add(30*time.Minute)))
	if sender.count() != 1 {
		t.Fatalf("missed during downtime: want 1 message after restart, got %d", sender.count())
	}
	tick(t, dispatcherAt(openStore(t), sender, ten.Add(31*time.Minute)))
	if sender.count() != 1 {
		t.Fatalf("restart sent the reminder again: %d messages", sender.count())
	}
}

// Killed after claiming, before recording the result: the message may be out.
func TestCrashWhileSendingIsNotResent(t *testing.T) {
	st := openStore(t)
	addReminder(t, st, newUser(t, st), "r1", ten)
	if due, err := st.ClaimDueReminder(context.Background(), ten, nine); err != nil || due == nil {
		t.Fatalf("claim: %v %v", due, err)
	}

	sender := &fakeSender{}
	tick(t, dispatcherAt(st, sender, ten.Add(claimTimeout+time.Second)))
	if sender.count() != 0 {
		t.Fatal("a delivery with unknown outcome was sent again")
	}
	wantStatus(t, st, "r1", "unknown")
}

func TestConcurrentInstancesSendOnce(t *testing.T) {
	st := openStore(t)
	uid := newUser(t, st)
	const reminders = 40
	for i := range reminders {
		addReminder(t, st, uid, fmt.Sprintf("r%d", i), ten)
	}

	sender := &fakeSender{}
	var wg sync.WaitGroup
	for range 6 {
		d := dispatcherAt(openStore(t), sender, ten)
		wg.Go(func() {
			if err := d.Tick(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if sender.count() != reminders {
		t.Fatalf("want exactly %d messages, got %d", reminders, sender.count())
	}
}

func TestRetriesOnlyWhenCertainlyNotSent(t *testing.T) {
	refused := &net.OpError{Op: "dial", Err: errors.New("connection refused")}
	limited := &telegram.APIError{StatusCode: 429}
	limited.Parameters.RetryAfter = 90

	for _, tc := range []struct {
		name    string
		err     error
		status  string
		wait    time.Duration
		resends bool
	}{
		{"connection refused", refused, "pending", 30 * time.Second, true},
		{"rate limited", limited, "pending", 90 * time.Second, true},
		{"timeout", context.DeadlineExceeded, "unknown", time.Hour, false},
		{"server error", &telegram.APIError{StatusCode: 502}, "unknown", time.Hour, false},
		{"bot blocked", &telegram.APIError{StatusCode: 403}, "failed", time.Hour, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := openStore(t)
			addReminder(t, st, newUser(t, st), "r1", ten)
			tick(t, dispatcherAt(st, &fakeSender{err: tc.err}, ten))
			wantStatus(t, st, "r1", tc.status)

			healthy := &fakeSender{}
			tick(t, dispatcherAt(st, healthy, ten.Add(tc.wait-time.Second)))
			if healthy.count() != 0 {
				t.Fatal("retried before the backoff ended")
			}
			tick(t, dispatcherAt(st, healthy, ten.Add(tc.wait)))
			if resent := healthy.count() == 1; resent != tc.resends {
				t.Fatalf("resent = %v, want %v", resent, tc.resends)
			}
		})
	}
}

func TestWhoGetsReminders(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, st *store.Postgres, uid string)
		at    time.Time
	}{
		{"disconnected", func(t *testing.T, st *store.Postgres, uid string) {
			if _, err := st.SetIntegrationStatus(context.Background(), uid, "telegram", "disconnected", ""); err != nil {
				t.Fatal(err)
			}
		}, ten},
		// The REST API accepts any account id, so it must not make the bot write to it.
		{"account id set without /start", func(t *testing.T, st *store.Postgres, uid string) {
			if _, err := st.SetIntegrationStatus(context.Background(), uid, "telegram", "connected", "999"); err != nil {
				t.Fatal(err)
			}
		}, ten},
		{"more than a day late", func(*testing.T, *store.Postgres, string) {}, ten.Add(maxLateness)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := openStore(t)
			uid := newUser(t, st)
			addReminder(t, st, uid, "r1", ten)
			tc.setup(t, st, uid)
			sender := &fakeSender{}
			tick(t, dispatcherAt(st, sender, tc.at))
			if sender.count() != 0 {
				t.Fatalf("nothing should be sent, got %v", sender.texts)
			}
			wantStatus(t, st, "r1", "pending")
		})
	}
}

func TestEditAfterDelivery(t *testing.T) {
	st := openStore(t)
	uid := newUser(t, st)
	addReminder(t, st, uid, "r1", ten)
	sender := &fakeSender{}
	tick(t, dispatcherAt(st, sender, ten))

	title, eleven := "Call Budi back", ten.Add(time.Hour)
	if _, err := st.UpdateReminder(context.Background(), uid, "r1", &title, nil); err != nil {
		t.Fatal(err)
	}
	tick(t, dispatcherAt(st, sender, eleven))
	if sender.count() != 1 {
		t.Fatal("editing the title sent the reminder again")
	}

	at := eleven.Format(time.RFC3339)
	if _, err := st.UpdateReminder(context.Background(), uid, "r1", nil, &at); err != nil {
		t.Fatal(err)
	}
	tick(t, dispatcherAt(st, sender, eleven))
	if sender.count() != 2 || !strings.Contains(sender.texts[1], title) {
		t.Fatalf("a rescheduled reminder must be sent at its new time: %v", sender.texts)
	}
}

// Shutdown during a send: the send finishes and its outcome is recorded.
func TestShutdownWhileSending(t *testing.T) {
	st := openStore(t)
	uid := newUser(t, st)
	addReminder(t, st, uid, "r1", ten)
	addReminder(t, st, uid, "r2", ten.Add(time.Second))

	ctx, cancel := context.WithCancel(context.Background())
	sender := &fakeSender{hook: cancel}
	dispatcherAt(st, sender, ten.Add(time.Minute)).Run(ctx)

	if sender.count() != 1 {
		t.Fatalf("no new send may start after shutdown, got %d", sender.count())
	}
	wantStatus(t, st, "r1", "sent")
	wantStatus(t, st, "r2", "pending")
}
