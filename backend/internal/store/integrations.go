package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/domain"
)

const integrationCols = `id, user_id, provider, external_account_id, status,
	to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
	to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`

// ListIntegrations mengembalikan seluruh integrasi user (kosong bila belum ada).
func (p *Postgres) ListIntegrations(ctx context.Context, userID string) ([]domain.Integration, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT `+integrationCols+` FROM integrations WHERE user_id=$1 ORDER BY provider`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Integration
	for rows.Next() {
		var it domain.Integration
		if err := rows.Scan(&it.ID, &it.UserID, &it.Provider, &it.ExternalAccountID,
			&it.Status, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// EnsureIntegration memastikan row integrasi provider ada (default disconnected),
// lalu mengembalikannya.
func (p *Postgres) EnsureIntegration(ctx context.Context, userID, provider string) (*domain.Integration, error) {
	if _, err := p.pool.Exec(ctx,
		`INSERT INTO integrations (id, user_id, provider) VALUES ($1,$2,$3)
		 ON CONFLICT (user_id, provider) DO NOTHING`,
		newID(), userID, provider); err != nil {
		return nil, err
	}
	return p.GetIntegration(ctx, userID, provider)
}

func (p *Postgres) GetIntegration(ctx context.Context, userID, provider string) (*domain.Integration, error) {
	var it domain.Integration
	err := p.pool.QueryRow(ctx,
		`SELECT `+integrationCols+` FROM integrations WHERE user_id=$1 AND provider=$2`,
		userID, provider).
		Scan(&it.ID, &it.UserID, &it.Provider, &it.ExternalAccountID,
			&it.Status, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &it, nil
}

// SetIntegrationStatus menandai status (connected/disconnected) + account id.
func (p *Postgres) SetIntegrationStatus(ctx context.Context, userID, provider, status, externalID string) (*domain.Integration, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := p.pool.Exec(ctx,
		`UPDATE integrations SET status=$1, external_account_id=$2, updated_at=$3 WHERE user_id=$4 AND provider=$5`,
		status, externalID, now, userID, provider); err != nil {
		return nil, err
	}
	return p.GetIntegration(ctx, userID, provider)
}

// GetUserIDByIntegration mengembalikan user yang integration-nya connected
// dgn externalAccountID tsb (E2E-TELEGRAM-007: hanya authorized sender).
func (p *Postgres) GetUserIDByIntegration(ctx context.Context, provider, externalAccountID string) (string, error) {
	var uid string
	err := p.pool.QueryRow(ctx,
		`SELECT user_id FROM integrations
		 WHERE provider=$1 AND external_account_id=$2 AND status='connected'`,
		provider, externalAccountID).Scan(&uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return uid, nil
}
