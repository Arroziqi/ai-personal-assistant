package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

var ErrInboxNotFound = errors.New("inbox item not found")

// CreateInboxItem menyimpan capture baru (unprocessed).
func (p *Postgres) CreateInboxItem(ctx context.Context, it *domain.InboxItem) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO inbox_items (id, user_id, source, content, content_type, processing_status)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		it.ID, it.UserID, it.Source, it.Content, it.ContentType, it.ProcessingStatus)
	return err
}

// ListInboxItems mengembalikan capture milik user, terbaru dulu.
func (p *Postgres) ListInboxItems(ctx context.Context, userID string) ([]domain.InboxItem, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, user_id, source, content, content_type, processing_status, ai_result,
		        to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		        to_char(processed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		 FROM inbox_items WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.InboxItem
	for rows.Next() {
		var it domain.InboxItem
		var aiResult json.RawMessage
		if err := rows.Scan(&it.ID, &it.UserID, &it.Source, &it.Content, &it.ContentType,
			&it.ProcessingStatus, &aiResult, &it.CreatedAt, &it.ProcessedAt); err != nil {
			return nil, err
		}
		if len(aiResult) > 0 && string(aiResult) != "null" {
			it.AIResult = aiResult
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// ProcessInboxItem menandai capture processed + menyimpan hasil AI.
func (p *Postgres) ProcessInboxItem(ctx context.Context, userID, id string, result json.RawMessage) (*domain.InboxItem, error) {
	processed := nowSQL()
	tag, err := p.pool.Exec(ctx,
		`UPDATE inbox_items SET processing_status=$1, ai_result=$2, processed_at=$3
		 WHERE user_id=$4 AND id=$5`,
		domain.InboxProcessed, result, processed, userID, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrInboxNotFound
	}
	// baca kembali utk return konsisten
	rows, err := p.pool.Query(ctx,
		`SELECT id, user_id, source, content, content_type, processing_status, ai_result,
		        to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		        to_char(processed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		 FROM inbox_items WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, ErrInboxNotFound
	}
	var it domain.InboxItem
	var aiRes json.RawMessage
	if err := rows.Scan(&it.ID, &it.UserID, &it.Source, &it.Content, &it.ContentType,
		&it.ProcessingStatus, &aiRes, &it.CreatedAt, &it.ProcessedAt); err != nil {
		return nil, err
	}
	if len(aiRes) > 0 && string(aiRes) != "null" {
		it.AIResult = aiRes
	}
	return &it, nil
}

var _ = pgx.ErrNoRows

// DeleteInboxItem menghapus capture.
func (p *Postgres) DeleteInboxItem(ctx context.Context, userID, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM inbox_items WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInboxNotFound
	}
	return nil
}
