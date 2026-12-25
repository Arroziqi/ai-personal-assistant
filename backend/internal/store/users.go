package store

import (
	"context"
	"errors"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

var ErrEmailTaken = errors.New("email already taken")

// CreateUser menyimpan user baru. Error ErrEmailTaken bila email terpakai.
func (p *Postgres) CreateUser(ctx context.Context, u *domain.User) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO users (id, name, email, password_hash) VALUES ($1,$2,$3,$4)`,
		u.ID, u.Name, u.Email, u.PasswordHash)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrEmailTaken
		}
		return err
	}
	return nil
}

func (p *Postgres) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := p.pool.QueryRow(ctx,
		`SELECT id, name, email, password_hash FROM users WHERE email=$1`, email).
		Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (p *Postgres) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	var u domain.User
	err := p.pool.QueryRow(ctx,
		`SELECT id, name, email, password_hash FROM users WHERE id=$1`, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
