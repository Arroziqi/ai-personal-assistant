package store

import (
	"context"
	"errors"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

var ErrReminderNotFound = errors.New("reminder not found")

const reminderCols = `id, user_id, title,
	to_char(remind_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
	task_id,
	to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
	to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`

// CreateReminder menyimpan reminder.
func (p *Postgres) CreateReminder(ctx context.Context, r *domain.Reminder) error {
	t, err := time.Parse(time.RFC3339, r.RemindAt)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx,
		`INSERT INTO reminders (id, user_id, title, remind_at, task_id) VALUES ($1,$2,$3,$4,$5)`,
		r.ID, r.UserID, r.Title, t.UTC(), r.TaskID)
	return err
}

// ListReminders mengembalikan seluruh reminder user.
func (p *Postgres) ListReminders(ctx context.Context, userID string) ([]domain.Reminder, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT `+reminderCols+` FROM reminders WHERE user_id=$1 ORDER BY remind_at ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Reminder
	for rows.Next() {
		var r domain.Reminder
		if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.RemindAt, &r.TaskID, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListUpcomingReminders mengembalikan reminder yg remindAt-nya >= now.
func (p *Postgres) ListUpcomingReminders(ctx context.Context, userID string) ([]domain.Reminder, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT `+reminderCols+` FROM reminders WHERE user_id=$1 AND remind_at >= $2 ORDER BY remind_at ASC`,
		userID, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Reminder
	for rows.Next() {
		var r domain.Reminder
		if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.RemindAt, &r.TaskID, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (p *Postgres) GetReminder(ctx context.Context, userID, id string) (*domain.Reminder, error) {
	var r domain.Reminder
	err := p.pool.QueryRow(ctx,
		`SELECT `+reminderCols+` FROM reminders WHERE user_id=$1 AND id=$2`, userID, id).
		Scan(&r.ID, &r.UserID, &r.Title, &r.RemindAt, &r.TaskID, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrReminderNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// UpdateReminder memperbarui title dan/atau remind_at.
func (p *Postgres) UpdateReminder(ctx context.Context, userID, id string, title *string, remindAt *string) (*domain.Reminder, error) {
	existing, err := p.GetReminder(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if title != nil {
		existing.Title = *title
	}
	if remindAt != nil {
		t, perr := time.Parse(time.RFC3339, *remindAt)
		if perr != nil {
			return nil, perr
		}
		existing.RemindAt = t.UTC().Format(time.RFC3339)
	}
	if _, err := p.pool.Exec(ctx,
		`UPDATE reminders SET title=$1, remind_at=$2::timestamptz, updated_at=now(),
			-- a new time is a new delivery; editing only the title must not send twice
			delivery_status   = CASE WHEN $5 AND date_trunc('second', remind_at) <> $2::timestamptz THEN 'pending' ELSE delivery_status END,
			delivery_attempts = CASE WHEN $5 AND date_trunc('second', remind_at) <> $2::timestamptz THEN 0 ELSE delivery_attempts END,
			next_attempt_at   = CASE WHEN $5 AND date_trunc('second', remind_at) <> $2::timestamptz THEN NULL ELSE next_attempt_at END
		 WHERE user_id=$3 AND id=$4`,
		existing.Title, existing.RemindAt, userID, id, remindAt != nil); err != nil {
		return nil, err
	}
	return existing, nil
}

func (p *Postgres) DeleteReminder(ctx context.Context, userID, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM reminders WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrReminderNotFound
	}
	return nil
}
