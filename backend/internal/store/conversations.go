package store

import (
	"context"
	"errors"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

var ErrConversationNotFound = errors.New("conversation not found")

func (p *Postgres) CreateConversation(ctx context.Context, c *domain.Conversation) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO conversations (id, user_id) VALUES ($1,$2)`,
		c.ID, c.UserID)
	return err
}

func (p *Postgres) ListConversations(ctx context.Context, userID string) ([]domain.Conversation, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id,
		        to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		        to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		 FROM conversations WHERE user_id=$1 ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Conversation
	for rows.Next() {
		var c domain.Conversation
		if err := rows.Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetConversation memastikan konversasi milik user.
func (p *Postgres) GetConversation(ctx context.Context, userID, id string) (*domain.Conversation, error) {
	var c domain.Conversation
	err := p.pool.QueryRow(ctx,
		`SELECT id,
		        to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		        to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		 FROM conversations WHERE user_id=$1 AND id=$2`, userID, id).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrConversationNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (p *Postgres) CreateMessage(ctx context.Context, m *domain.Message) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO messages (id, conversation_id, role, text) VALUES ($1,$2,$3,$4)`,
		m.ID, m.ConversationID, m.Role, m.Text)
	return err
}

func (p *Postgres) ListMessages(ctx context.Context, userID, conversationID string) ([]domain.Message, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT m.id, m.conversation_id, m.role, m.text,
		        to_char(m.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		 FROM messages m JOIN conversations c ON c.id = m.conversation_id
		 WHERE c.user_id=$1 AND m.conversation_id=$2 ORDER BY m.created_at ASC`,
		userID, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Message
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Text, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
