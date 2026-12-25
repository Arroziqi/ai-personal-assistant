-- Reminder delivery state (ADR-007). Mirrors the auto-migration in store/postgres.go.
-- delivery_status: pending -> sending -> sent | failed | unknown
-- integrations.verified_at: set only when the account sent /start to the bot.

ALTER TABLE integrations ADD COLUMN IF NOT EXISTS verified_at TIMESTAMPTZ;
ALTER TABLE reminders ADD COLUMN IF NOT EXISTS delivery_status TEXT NOT NULL DEFAULT 'pending';
ALTER TABLE reminders ADD COLUMN IF NOT EXISTS delivery_attempts INT NOT NULL DEFAULT 0;
ALTER TABLE reminders ADD COLUMN IF NOT EXISTS claimed_at TIMESTAMPTZ;
ALTER TABLE reminders ADD COLUMN IF NOT EXISTS next_attempt_at TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS idx_reminders_due ON reminders(remind_at) WHERE delivery_status = 'pending';
