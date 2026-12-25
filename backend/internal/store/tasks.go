package store

import (
	"context"
	"errors"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskFilter struct {
	UserID string
	Status string
}

const taskCols = `id, user_id, title, description, status, priority, due_date::text, to_char(due_time, 'HH24:MI'), project_id::text, to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), to_char(completed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`

// CreateTask menyimpan task baru.
func (p *Postgres) CreateTask(ctx context.Context, t *domain.Task) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO tasks (id, user_id, title, description, status, priority, due_date, due_time, project_id)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		t.ID, t.UserID, t.Title, t.Description, t.Status, t.Priority, t.DueDate, t.DueTime, t.ProjectID)
	return err
}

// ListTasks mengembalikan task milik user (opsional filter status).
func (p *Postgres) ListTasks(ctx context.Context, f TaskFilter) ([]domain.Task, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT `+taskCols+` FROM tasks WHERE user_id=$1 AND ($2='' OR status=$2)
		 ORDER BY created_at DESC`, f.UserID, f.Status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Task
	for rows.Next() {
		var t domain.Task
		if err := scanTask(rows, &t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (p *Postgres) GetTask(ctx context.Context, userID, id string) (*domain.Task, error) {
	row := p.pool.QueryRow(ctx,
		`SELECT `+taskCols+` FROM tasks WHERE user_id=$1 AND id=$2`, userID, id)
	var t domain.Task
	if err := scanTask(row, &t); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return &t, nil
}

// UpdateTask memperbarui kolom yang dipatch, mengembalikan task terbaru.
func (p *Postgres) UpdateTask(ctx context.Context, userID, id string, patch TaskPatch) (*domain.Task, error) {
	existing, err := p.GetTask(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if patch.Title != nil {
		existing.Title = *patch.Title
	}
	if patch.Description != nil {
		existing.Description = *patch.Description
	}
	if patch.Status != nil {
		existing.Status = *patch.Status
		if *patch.Status == domain.TaskStatusCompleted {
			com := nowSQL()
			existing.CompletedAt = &com
		} else {
			existing.CompletedAt = nil
		}
	}
	if patch.Priority != nil {
		existing.Priority = *patch.Priority
	}
	if patch.DueDate != nil {
		existing.DueDate = patch.DueDate
	}
	if patch.DueTime != nil {
		existing.DueTime = patch.DueTime
	}
	existing.UpdatedAt = nowSQL()

	_, err = p.pool.Exec(ctx,
		`UPDATE tasks SET title=$1, description=$2, status=$3, priority=$4, due_date=$5, due_time=$6, project_id=$7, updated_at=$8, completed_at=$9
		 WHERE user_id=$10 AND id=$11`,
		existing.Title, existing.Description, existing.Status, existing.Priority,
		existing.DueDate, existing.DueTime, existing.ProjectID, existing.UpdatedAt,
		existing.CompletedAt, userID, id)
	if err != nil {
		return nil, err
	}
	return existing, nil
}

func (p *Postgres) DeleteTask(ctx context.Context, userID, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM tasks WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// TaskPatch field pointer opsional; non-nil = ingin diubah.
type TaskPatch struct {
	Title       *string
	Description *string
	Status      *string
	Priority    *string
	DueDate     *string
	DueTime     *string
}

func scanTask(row interface{ Scan(...any) error }, t *domain.Task) error {
	return row.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.DueDate, &t.DueTime, &t.ProjectID, &t.CreatedAt, &t.UpdatedAt, &t.CompletedAt)
}
