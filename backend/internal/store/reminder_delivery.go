package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// DueReminder is a reminder this process has claimed and must now send.
type DueReminder struct {
	ID                string
	Title             string
	RemindAt          time.Time
	Attempt           int
	ClaimedAt         time.Time // identifies this claim when the outcome is written
	TelegramAccountID string
}

// ClaimDueReminder marks one due reminder as 'sending' and returns it, or nil when
// nothing is due. The claim is committed before anything is sent, so neither a
// second instance nor a restart can pick the same reminder again.
func (p *Postgres) ClaimDueReminder(ctx context.Context, now, notBefore time.Time) (*DueReminder, error) {
	var d DueReminder
	err := p.pool.QueryRow(ctx, `
		UPDATE reminders r
		SET delivery_status='sending', claimed_at=$1, delivery_attempts=r.delivery_attempts+1
		FROM (
			SELECT rem.id, i.external_account_id
			FROM reminders rem
			JOIN integrations i ON i.user_id=rem.user_id AND i.provider='telegram'
				AND i.status='connected' AND i.verified_at IS NOT NULL
			WHERE rem.delivery_status='pending'
				AND rem.remind_at <= $1 AND rem.remind_at > $2
				AND (rem.next_attempt_at IS NULL OR rem.next_attempt_at <= $1)
			ORDER BY rem.remind_at
			LIMIT 1
			FOR UPDATE OF rem SKIP LOCKED
		) due
		WHERE r.id=due.id
		RETURNING r.id, r.title, r.remind_at, r.delivery_attempts, r.claimed_at, due.external_account_id`,
		now.UTC(), notBefore.UTC()).
		Scan(&d.ID, &d.Title, &d.RemindAt, &d.Attempt, &d.ClaimedAt, &d.TelegramAccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// FinishReminder records the final outcome of a claim: sent, failed or unknown.
func (p *Postgres) FinishReminder(ctx context.Context, d *DueReminder, status string) error {
	_, err := p.pool.Exec(ctx,
		`UPDATE reminders SET delivery_status=$1
		 WHERE id=$2 AND delivery_status='sending' AND claimed_at=$3`,
		status, d.ID, d.ClaimedAt)
	return err
}

// RetryReminder releases a claim whose message certainly did not go out.
func (p *Postgres) RetryReminder(ctx context.Context, d *DueReminder, at time.Time) error {
	_, err := p.pool.Exec(ctx,
		`UPDATE reminders SET delivery_status='pending', next_attempt_at=$1
		 WHERE id=$2 AND delivery_status='sending' AND claimed_at=$3`,
		at.UTC(), d.ID, d.ClaimedAt)
	return err
}

// ExpireClaims closes claims left behind by a crash between claiming and recording
// the outcome. They may have been sent, so they are not sent again.
func (p *Postgres) ExpireClaims(ctx context.Context, claimedBefore time.Time) (int64, error) {
	tag, err := p.pool.Exec(ctx,
		`UPDATE reminders SET delivery_status='unknown'
		 WHERE delivery_status='sending' AND claimed_at < $1`, claimedBefore.UTC())
	return tag.RowsAffected(), err
}
