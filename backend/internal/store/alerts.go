package store

import (
	"context"
	"fmt"
	"time"

	"thaione/backend/internal/model"
)

const subscriptionColumns = `id, user_id, place, camera_key, created_at`
const alertColumns = `id, user_id, kind, place, level, message, camera_key, observed_at, read_at, created_at`

func scanSubscription(row interface{ Scan(...any) error }) (model.AlertSubscription, error) {
	var s model.AlertSubscription
	err := row.Scan(&s.ID, &s.UserID, &s.Place, &s.CameraKey, &s.CreatedAt)
	return s, err
}

func scanAlert(row interface{ Scan(...any) error }) (model.Alert, error) {
	var a model.Alert
	err := row.Scan(&a.ID, &a.UserID, &a.Kind, &a.Place, &a.Level, &a.Message, &a.CameraKey, &a.ObservedAt, &a.ReadAt, &a.CreatedAt)
	a.Public = a.UserID == nil
	a.Read = a.ReadAt != nil
	return a, err
}

// CreateSubscription follows a place; following the same place again updates its camera.
func (s *Store) CreateSubscription(ctx context.Context, userID int64, place, cameraKey string) (model.AlertSubscription, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO alert_subscriptions (user_id, place, camera_key) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, place) DO UPDATE SET camera_key = EXCLUDED.camera_key
		RETURNING `+subscriptionColumns, userID, place, cameraKey)
	sub, err := scanSubscription(row)
	if err != nil {
		return sub, fmt.Errorf("create subscription: %w", err)
	}
	return sub, nil
}

// ListSubscriptions returns one user's followed places.
func (s *Store) ListSubscriptions(ctx context.Context, userID int64) ([]model.AlertSubscription, error) {
	return s.querySubscriptions(ctx, `SELECT `+subscriptionColumns+` FROM alert_subscriptions WHERE user_id = $1 ORDER BY created_at DESC`, userID)
}

// AllSubscriptions returns every followed place, for the watcher.
func (s *Store) AllSubscriptions(ctx context.Context) ([]model.AlertSubscription, error) {
	return s.querySubscriptions(ctx, `SELECT `+subscriptionColumns+` FROM alert_subscriptions ORDER BY id`)
}

func (s *Store) querySubscriptions(ctx context.Context, sql string, args ...any) ([]model.AlertSubscription, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()
	items := []model.AlertSubscription{}
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		items = append(items, sub)
	}
	return items, rows.Err()
}

// DeleteSubscription removes one of the user's subscriptions.
func (s *Store) DeleteSubscription(ctx context.Context, userID, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM alert_subscriptions WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return modelNotFound
	}
	return nil
}

// RecentAlertExists reports an alert for the same recipient, place and level since a time.
// A nil userID means the public alert.
func (s *Store) RecentAlertExists(ctx context.Context, userID *int64, place, level string, since time.Time) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM alerts WHERE user_id IS NOT DISTINCT FROM $1 AND place = $2 AND level = $3 AND created_at >= $4)`,
		userID, place, level, since).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check recent alert: %w", err)
	}
	return exists, nil
}

// InsertAlert stores an alert.
func (s *Store) InsertAlert(ctx context.Context, a model.Alert) (model.Alert, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO alerts (user_id, kind, place, level, message, camera_key, observed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+alertColumns,
		a.UserID, a.Kind, a.Place, a.Level, a.Message, a.CameraKey, a.ObservedAt)
	saved, err := scanAlert(row)
	if err != nil {
		return saved, fmt.Errorf("insert alert: %w", err)
	}
	return saved, nil
}

// ListAlerts returns the newest alerts of a user plus public alerts; nil userID gives public only.
func (s *Store) ListAlerts(ctx context.Context, userID *int64, limit int) ([]model.Alert, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+alertColumns+` FROM alerts
		WHERE user_id IS NULL OR ($1::bigint IS NOT NULL AND user_id = $1)
		ORDER BY created_at DESC, id DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	defer rows.Close()
	items := []model.Alert{}
	for rows.Next() {
		a, err := scanAlert(rows)
		if err != nil {
			return nil, fmt.Errorf("scan alert: %w", err)
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

// MarkAlertRead marks the user's own alert read. Public alerts are shared, so
// marking one is accepted without a change; anything else is not found.
func (s *Store) MarkAlertRead(ctx context.Context, userID, id int64) error {
	tag, err := s.pool.Exec(ctx, `UPDATE alerts SET read_at = COALESCE(read_at, now()) WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("mark alert read: %w", err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	var public bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM alerts WHERE id = $1 AND user_id IS NULL)`, id).Scan(&public); err != nil {
		return fmt.Errorf("check public alert: %w", err)
	}
	if !public {
		return modelNotFound
	}
	return nil
}
