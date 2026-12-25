package store

import (
	"context"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
)

// SearchResult hasil pencarian lintas entity (SRS 7.12).
type SearchResult struct {
	Tasks     []domain.Task     `json:"tasks"`
	Notes     []domain.Note     `json:"notes"`
	Reminders []domain.Reminder `json:"reminders"`
}

// Search mencari task, note, reminder milik user berdasarkan keyword (ILIKE).
// Empty keyword mengembalikan struct kosong.
func (p *Postgres) Search(ctx context.Context, userID, q string) (*SearchResult, error) {
	res := &SearchResult{Tasks: []domain.Task{}, Notes: []domain.Note{}, Reminders: []domain.Reminder{}}
	if q == "" {
		return res, nil
	}
	like := "%" + q + "%"

	rows, err := p.pool.Query(ctx,
		`SELECT `+taskCols+` FROM tasks WHERE user_id=$1 AND (title ILIKE $2 OR description ILIKE $2) ORDER BY created_at DESC`,
		userID, like)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var t domain.Task
		if err := scanTask(rows, &t); err != nil {
			rows.Close()
			return nil, err
		}
		res.Tasks = append(res.Tasks, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = p.pool.Query(ctx,
		`SELECT `+noteCols+` FROM notes WHERE user_id=$1 AND (title ILIKE $2 OR content ILIKE $2) ORDER BY updated_at DESC`,
		userID, like)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var n domain.Note
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		res.Notes = append(res.Notes, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = p.pool.Query(ctx,
		`SELECT `+reminderCols+` FROM reminders WHERE user_id=$1 AND title ILIKE $2 ORDER BY remind_at ASC`,
		userID, like)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var r domain.Reminder
		if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.RemindAt, &r.TaskID, &r.CreatedAt, &r.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		res.Reminders = append(res.Reminders, r)
	}
	rows.Close()
	return res, rows.Err()
}
