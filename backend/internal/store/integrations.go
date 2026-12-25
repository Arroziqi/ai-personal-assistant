package store

import (
	"context"
	"errors"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/jackc/pgx/v5"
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
		`UPDATE integrations SET status=$1, external_account_id=$2, updated_at=$3, verified_at=NULL WHERE user_id=$4 AND provider=$5`,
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

// CreateLinkToken menyimpan one-time token untuk flow /start <token>.
// Token sudah di-random di sisi caller; hanya disimpan di sini.
func (p *Postgres) CreateLinkToken(ctx context.Context, token, userID string, ttl time.Duration) error {
	expires := time.Now().UTC().Add(ttl)
	_, err := p.pool.Exec(ctx,
		`INSERT INTO telegram_link_tokens (token, user_id, expires_at) VALUES ($1,$2,$3)`,
		token, userID, expires)
	return err
}

// ConsumeLinkToken me-resolve token ke user_id DAN menandai consumed.
// Return ("", nil) bila token tidak ada / kedaluwarsa / sudah pernah dipakai.
func (p *Postgres) ConsumeLinkToken(ctx context.Context, token string) (string, error) {
	var uid string
	err := p.pool.QueryRow(ctx,
		`UPDATE telegram_link_tokens
		 SET consumed_at = now()
		 WHERE token=$1 AND consumed_at IS NULL AND expires_at > now()
		 RETURNING user_id`, token).Scan(&uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return uid, nil
}

// BindTelegramAccount mengikat telegramFromID ke user + menandai connected.
// Idempotent: kalau user sudah punya account_id berbeda, di-overwrite.
func (p *Postgres) BindTelegramAccount(ctx context.Context, userID, telegramFromID string) (*domain.Integration, error) {
	if _, err := p.EnsureIntegration(ctx, userID, "telegram"); err != nil {
		return nil, err
	}
	return p.SetIntegrationStatus(ctx, userID, "telegram", domain.IntegrationConnected, telegramFromID)
}

// LinkTelegramFromBot links an account that proved itself by sending /start to the
// bot. Only these links receive reminders: the REST endpoints accept any account
// id, so they must not be able to make the bot message a stranger.
func (p *Postgres) LinkTelegramFromBot(ctx context.Context, userID, telegramFromID string) (*domain.Integration, error) {
	if _, err := p.BindTelegramAccount(ctx, userID, telegramFromID); err != nil {
		return nil, err
	}
	if _, err := p.pool.Exec(ctx,
		`UPDATE integrations SET verified_at=now()
		 WHERE user_id=$1 AND provider='telegram' AND external_account_id=$2`,
		userID, telegramFromID); err != nil {
		return nil, err
	}
	return p.GetIntegration(ctx, userID, "telegram")
}

// GetUserIDByTelegramAccount helper untuk look up user by external_account_id
// tanpa filter status (dipakai saat /start untuk cek apakah sender ini
// sudah pernah di-bind ke user lain — deteksi akun ganti).
func (p *Postgres) GetUserIDByTelegramAccount(ctx context.Context, telegramFromID string) (string, error) {
	var uid string
	err := p.pool.QueryRow(ctx,
		`SELECT user_id FROM integrations
		 WHERE provider='telegram' AND external_account_id=$1`,
		telegramFromID).Scan(&uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return uid, nil
}
