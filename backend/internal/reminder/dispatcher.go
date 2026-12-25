// Package reminder delivers due reminders to Telegram (SRS 7.21, ADR-007).
package reminder

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/telegram"
)

const (
	pollInterval = 15 * time.Second
	sendTimeout  = 15 * time.Second
	// A claim older than this belongs to a process that died while sending.
	claimTimeout = 2 * time.Minute
	// Reminders missed by more than this (long downtime, Telegram linked days
	// later) stay visible in the app but are not sent.
	maxLateness = 24 * time.Hour
	maxBackoff  = 15 * time.Minute
)

// Dispatcher polls Postgres for due reminders. All state lives in the database, so
// a restart continues where the previous process stopped.
type Dispatcher struct {
	store  *store.Postgres
	sender telegram.Sender
	loc    *time.Location
	now    func() time.Time
}

func NewDispatcher(st *store.Postgres, sender telegram.Sender, loc *time.Location) *Dispatcher {
	return &Dispatcher{store: st, sender: sender, loc: loc, now: time.Now}
}

// Run blocks until ctx is cancelled. A message being sent is allowed to finish.
func (d *Dispatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		if err := d.Tick(ctx); err != nil && ctx.Err() == nil {
			log.Printf("reminder dispatch: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Tick sends everything that is due now, one claim at a time, so a crash can leave
// at most one reminder per process with an unknown outcome.
func (d *Dispatcher) Tick(ctx context.Context) error {
	n, err := d.store.ExpireClaims(ctx, d.now().Add(-claimTimeout))
	if err != nil {
		return err
	}
	if n > 0 {
		log.Printf("reminder dispatch: %d interrupted deliveries marked unknown, not resent", n)
	}
	for ctx.Err() == nil {
		now := d.now()
		due, err := d.store.ClaimDueReminder(ctx, now, now.Add(-maxLateness))
		if err != nil {
			return err
		}
		if due == nil {
			return nil
		}
		if err := d.deliver(context.WithoutCancel(ctx), due); err != nil {
			return err
		}
	}
	return nil
}

func (d *Dispatcher) deliver(ctx context.Context, due *store.DueReminder) error {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout+5*time.Second)
	defer cancel()

	chatID, err := strconv.ParseInt(due.TelegramAccountID, 10, 64)
	if err != nil {
		return d.store.FinishReminder(ctx, due, "failed")
	}

	sendCtx, cancelSend := context.WithTimeout(ctx, sendTimeout)
	defer cancelSend()
	text := fmt.Sprintf("⏰ Reminder: %s (%s)", due.Title, due.RemindAt.In(d.loc).Format("Mon 2 Jan, 15:04"))
	sendErr := d.sender.SendMessage(sendCtx, chatID, text)
	if sendErr == nil {
		return d.store.FinishReminder(ctx, due, "sent")
	}

	log.Printf("reminder %s attempt %d: %v", due.ID, due.Attempt, sendErr)
	switch outcome, wait := telegram.Classify(sendErr); outcome {
	case telegram.NotSent:
		return d.store.RetryReminder(ctx, due, d.now().Add(max(wait, backoff(due.Attempt))))
	case telegram.Rejected:
		return d.store.FinishReminder(ctx, due, "failed")
	default:
		return d.store.FinishReminder(ctx, due, "unknown")
	}
}

// backoff doubles from 30 seconds up to maxBackoff.
func backoff(attempt int) time.Duration {
	wait := 30 * time.Second
	for i := 1; i < attempt && wait < maxBackoff; i++ {
		wait *= 2
	}
	return min(wait, maxBackoff)
}
