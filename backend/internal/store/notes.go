package store

import (
	"context"
	"errors"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

var ErrNoteNotFound = errors.New("note not found")

const noteCols = `id, user_id, title, content,
	to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
	to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`

func (p *Postgres) CreateNote(ctx context.Context, n *domain.Note) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO notes (id, user_id, title, content) VALUES ($1,$2,$3,$4)`,
		n.ID, n.UserID, n.Title, n.Content)
	return err
}

func (p *Postgres) ListNotes(ctx context.Context, userID string) ([]domain.Note, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT `+noteCols+` FROM notes WHERE user_id=$1 ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Note
	for rows.Next() {
		var n domain.Note
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (p *Postgres) GetNote(ctx context.Context, userID, id string) (*domain.Note, error) {
	var n domain.Note
	err := p.pool.QueryRow(ctx,
		`SELECT `+noteCols+` FROM notes WHERE user_id=$1 AND id=$2`, userID, id).
		Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoteNotFound
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// UpdateNote memperbarui title dan/atau content (satu update).
func (p *Postgres) UpdateNote(ctx context.Context, userID, id string, title, content *string) (*domain.Note, error) {
	n, err := p.GetNote(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if title != nil {
		n.Title = *title
	}
	if content != nil {
		n.Content = *content
	}
	n.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if _, err := p.pool.Exec(ctx,
		`UPDATE notes SET title=$1, content=$2, updated_at=$3 WHERE user_id=$4 AND id=$5`,
		n.Title, n.Content, n.UpdatedAt, userID, id); err != nil {
		return nil, err
	}
	return n, nil
}

func (p *Postgres) DeleteNote(ctx context.Context, userID, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM notes WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNoteNotFound
	}
	return nil
}
