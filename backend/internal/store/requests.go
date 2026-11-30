package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"thaione/backend/internal/model"
	"thaione/backend/internal/requests"
)

const requestColumns = `r.id, r.request_no, r.user_id, r.submission_id, r.service, r.status, r.created_at, r.updated_at`

func scanRequest(row interface{ Scan(...any) error }, extra ...any) (model.Request, error) {
	var r model.Request
	dest := append([]any{&r.ID, &r.RequestNo, &r.UserID, &r.SubmissionID, &r.Service, &r.Status, &r.CreatedAt, &r.UpdatedAt}, extra...)
	return r, row.Scan(dest...)
}

const maxNumberRetries = 5

// CreateRequest files a submission as a request with a new number and a first history row (FR6.1).
func (s *Store) CreateRequest(ctx context.Context, userID, submissionID int64, service string, now time.Time) (model.Request, error) {
	var lastErr error
	for attempt := 0; attempt < maxNumberRetries; attempt++ {
		r, err := s.tryCreateRequest(ctx, userID, submissionID, service, now)
		if err == nil {
			return r, nil
		}
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
			return model.Request{}, err
		}
		lastErr = err
	}
	return model.Request{}, fmt.Errorf("allocate request number: %w", lastErr)
}

func (s *Store) tryCreateRequest(ctx context.Context, userID, submissionID int64, service string, now time.Time) (model.Request, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Request{}, err
	}
	defer tx.Rollback(ctx)
	prefix := requests.NumberPrefix(now)
	var last string
	err = tx.QueryRow(ctx, `SELECT COALESCE(max(request_no), '') FROM requests WHERE request_no LIKE $1 || '%'`, prefix).Scan(&last)
	if err != nil {
		return model.Request{}, fmt.Errorf("read last request number: %w", err)
	}
	seq := 1
	if last != "" {
		n, _ := strconv.Atoi(strings.TrimPrefix(last, prefix))
		seq = n + 1
	}
	r, err := scanRequest(tx.QueryRow(ctx, `
		INSERT INTO requests AS r (request_no, user_id, submission_id, service, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 'submitted', $5, $5)
		RETURNING `+requestColumns, requests.FormatNumber(now, seq), userID, submissionID, service, now))
	if err != nil {
		return model.Request{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO request_status_history (request_id, from_status, to_status, changed_by, changed_at)
		VALUES ($1, '', 'submitted', $2, $3)`, r.ID, userID, now); err != nil {
		return model.Request{}, fmt.Errorf("insert first history: %w", err)
	}
	return r, tx.Commit(ctx)
}

// ListRequests returns a user's requests, newest first (FR6.3).
func (s *Store) ListRequests(ctx context.Context, userID int64) ([]model.Request, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+requestColumns+` FROM requests r WHERE r.user_id = $1 ORDER BY r.id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list requests: %w", err)
	}
	defer rows.Close()
	items := []model.Request{}
	for rows.Next() {
		r, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, r)
	}
	return items, rows.Err()
}

// GetRequest loads a request with its history; callers check ownership.
func (s *Store) GetRequest(ctx context.Context, id int64) (model.RequestDetail, error) {
	r, err := scanRequest(s.pool.QueryRow(ctx, `SELECT `+requestColumns+` FROM requests r WHERE r.id = $1`, id))
	if err != nil {
		return model.RequestDetail{}, notFound(err)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT h.from_status, h.to_status, COALESCE(u.phone, u.name), h.note, h.changed_at
		FROM request_status_history h JOIN users u ON u.id = h.changed_by
		WHERE h.request_id = $1 ORDER BY h.id`, id)
	if err != nil {
		return model.RequestDetail{}, fmt.Errorf("request history: %w", err)
	}
	defer rows.Close()
	detail := model.RequestDetail{Request: r, History: []model.StatusChange{}}
	for rows.Next() {
		var h model.StatusChange
		if err := rows.Scan(&h.FromStatus, &h.ToStatus, &h.ChangedBy, &h.Note, &h.ChangedAt); err != nil {
			return model.RequestDetail{}, err
		}
		detail.History = append(detail.History, h)
	}
	return detail, rows.Err()
}

// ListAdminRequests returns every request for staff, optionally filtered by status (FR7.6).
func (s *Store) ListAdminRequests(ctx context.Context, status string) ([]model.AdminRequest, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+requestColumns+`, COALESCE(u.phone, u.name), t.title
		FROM requests r
		JOIN users u ON u.id = r.user_id
		JOIN form_submissions s ON s.id = r.submission_id
		JOIN form_templates t ON t.id = s.template_id
		WHERE ($1 = '' OR r.status = $1)
		ORDER BY r.id DESC`, status)
	if err != nil {
		return nil, fmt.Errorf("list admin requests: %w", err)
	}
	defer rows.Close()
	items := []model.AdminRequest{}
	for rows.Next() {
		var a model.AdminRequest
		r, err := scanRequest(rows, &a.UserPhone, &a.TemplateTitle)
		if err != nil {
			return nil, err
		}
		a.Request = r
		items = append(items, a)
	}
	return items, rows.Err()
}

// UpdateRequestStatus moves a request through the state machine and records history (FR6.2).
// It returns a *requests.TransitionError for an illegal change.
func (s *Store) UpdateRequestStatus(ctx context.Context, id, staffID int64, to, note string, now time.Time) (model.Request, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Request{}, err
	}
	defer tx.Rollback(ctx)
	var from string
	if err := tx.QueryRow(ctx, `SELECT status FROM requests WHERE id = $1 FOR UPDATE`, id).Scan(&from); err != nil {
		return model.Request{}, notFound(err)
	}
	if err := requests.CheckTransition(from, to); err != nil {
		return model.Request{}, err
	}
	r, err := scanRequest(tx.QueryRow(ctx, `
		UPDATE requests AS r SET status = $2, updated_at = $3 WHERE r.id = $1 RETURNING `+requestColumns, id, to, now))
	if err != nil {
		return model.Request{}, fmt.Errorf("update request status: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO request_status_history (request_id, from_status, to_status, changed_by, note, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, id, from, to, staffID, note, now); err != nil {
		return model.Request{}, fmt.Errorf("insert history: %w", err)
	}
	return r, tx.Commit(ctx)
}
