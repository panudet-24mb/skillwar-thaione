-- Document categories for grouping forms and a user's document history.
ALTER TABLE form_templates ADD COLUMN IF NOT EXISTS category TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS chat_messages_user_created ON chat_messages (user_id, created_at DESC);
