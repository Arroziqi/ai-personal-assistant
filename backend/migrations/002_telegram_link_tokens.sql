-- Telegram link tokens: one-time token issued by backend saat user
-- memulai connect Telegram, dikonsum saat bot menerima /start <token>
-- lalu from.id di-bind ke user_id via integration.external_account_id.

CREATE TABLE IF NOT EXISTS telegram_link_tokens (
    token       TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at  TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tg_link_user ON telegram_link_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_tg_link_expires ON telegram_link_tokens(expires_at);
