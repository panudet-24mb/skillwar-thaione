package store

import (
	"context"
	"encoding/json"
	"fmt"

	"thaione/backend/internal/model"
)

// SaveChatMessage stores one turn of a logged-in user's conversation (FR3.6).
func (s *Store) SaveChatMessage(ctx context.Context, userID int64, sessionID string, msg model.ChatMessage) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO chat_messages (user_id, session_id, role, content, sources)
		VALUES ($1, $2, $3, $4, $5)`,
		userID, sessionID, msg.Role, msg.Content, model.MarshalSources(msg.Sources))
	if err != nil {
		return fmt.Errorf("save chat message: %w", err)
	}
	return nil
}

// ChatHistory returns the last `limit` turns of a user's session, oldest first.
func (s *Store) ChatHistory(ctx context.Context, userID int64, sessionID string, limit int) ([]model.ChatMessage, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT role, content, sources, created_at FROM (
			SELECT id, role, content, sources, created_at FROM chat_messages
			WHERE user_id = $1 AND session_id = $2
			ORDER BY id DESC LIMIT $3
		) recent ORDER BY id`, userID, sessionID, limit)
	if err != nil {
		return nil, fmt.Errorf("chat history: %w", err)
	}
	defer rows.Close()
	items := []model.ChatMessage{}
	for rows.Next() {
		var m model.ChatMessage
		var raw []byte
		if err := rows.Scan(&m.Role, &m.Content, &raw, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan chat message: %w", err)
		}
		if err := json.Unmarshal(raw, &m.Sources); err != nil {
			return nil, fmt.Errorf("decode chat sources: %w", err)
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

// ChatSessions lists a user's conversations, most recent first. The title is the
// first question asked in each session.
func (s *Store) ChatSessions(ctx context.Context, userID int64, limit int) ([]model.ChatSession, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT session_id,
		       COALESCE((ARRAY_AGG(content ORDER BY id) FILTER (WHERE role = 'user'))[1], ''),
		       COUNT(*), MIN(created_at), MAX(created_at)
		FROM chat_messages WHERE user_id = $1
		GROUP BY session_id
		ORDER BY MAX(created_at) DESC
		LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("chat sessions: %w", err)
	}
	defer rows.Close()
	items := []model.ChatSession{}
	for rows.Next() {
		var c model.ChatSession
		if err := rows.Scan(&c.SessionID, &c.Title, &c.MessageCount, &c.StartedAt, &c.LastAt); err != nil {
			return nil, fmt.Errorf("scan chat session: %w", err)
		}
		items = append(items, c)
	}
	return items, rows.Err()
}
