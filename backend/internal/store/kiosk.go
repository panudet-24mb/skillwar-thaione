package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"thaione/backend/internal/kiosk"
	"thaione/backend/internal/model"
)

// GetHandbookEntry returns one handbook row for a kiosk service card.
func (s *Store) GetHandbookEntry(ctx context.Context, id string) (model.HandbookEntry, error) {
	var e model.HandbookEntry
	err := s.pool.QueryRow(ctx, `
		SELECT id, ministry, agency, procedure_name, procedure_type, category,
		       days::float8, fee::float8, doc_count, criteria, updated_at
		FROM handbook WHERE id = $1`, id).
		Scan(&e.ID, &e.Ministry, &e.Agency, &e.ProcedureName, &e.ProcedureType, &e.Category,
			&e.Days, &e.Fee, &e.DocCount, &e.Criteria, &e.UpdatedAt)
	return e, notFound(err)
}

// InsertUsage stores one anonymous kiosk count (no personal data).
func (s *Store) InsertUsage(ctx context.Context, kioskCode, event, category string, at time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO kiosk_usage (kiosk, event, category, created_at) VALUES ($1, $2, $3, $4)`,
		kioskCode, event, category, at)
	return err
}

const journeyColumns = `j.id, j.ref_code, j.user_id, j.service, j.handbook_id, j.template_id, COALESCE(t.title, ''),
	j.step, j.status, j.filled_keys, j.submission_id, j.request_id, COALESCE(r.request_no, ''),
	j.started_kiosk, j.last_kiosk, j.consent_at, j.expires_at, j.created_at, j.updated_at, j.draft`

const journeyFrom = ` FROM kiosk_journeys j
	LEFT JOIN form_templates t ON t.id = j.template_id
	LEFT JOIN requests r ON r.id = j.request_id`

func scanJourney(row interface{ Scan(...any) error }, extra ...any) (model.Journey, error) {
	var j model.Journey
	dest := append([]any{&j.ID, &j.RefCode, &j.UserID, &j.Service, &j.HandbookID, &j.TemplateID, &j.TemplateTitle,
		&j.Step, &j.Status, &j.FilledKeys, &j.SubmissionID, &j.RequestID, &j.RequestNo,
		&j.StartedKiosk, &j.LastKiosk, &j.ConsentAt, &j.ExpiresAt, &j.CreatedAt, &j.UpdatedAt, &j.SealedDraft}, extra...)
	err := row.Scan(dest...)
	if j.FilledKeys == nil {
		j.FilledKeys = []string{}
	}
	return j, err
}

func insertEvents(ctx context.Context, tx pgx.Tx, journeyID int64, events []model.JourneyEvent, at time.Time) error {
	for _, e := range events {
		actor := e.Actor
		if actor == "" {
			actor = "self"
		}
		created := e.CreatedAt
		if created.IsZero() {
			created = at
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO kiosk_journey_events (journey_id, kiosk, event, step, field_key, actor, input_mode, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			journeyID, e.Kiosk, e.Event, e.Step, e.FieldKey, actor, e.InputMode, created); err != nil {
			return fmt.Errorf("insert journey event: %w", err)
		}
	}
	return nil
}

// CreateJourney inserts a journey with a new reference code and its first log row.
func (s *Store) CreateJourney(ctx context.Context, j model.Journey, first model.JourneyEvent) (model.Journey, error) {
	var lastErr error
	for attempt := 0; attempt < maxNumberRetries; attempt++ {
		ref, err := kiosk.NewRefCode()
		if err != nil {
			return model.Journey{}, err
		}
		out, err := s.tryCreateJourney(ctx, j, ref, first)
		if err == nil {
			return out, nil
		}
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
			return model.Journey{}, err
		}
		lastErr = err
	}
	return model.Journey{}, fmt.Errorf("allocate journey reference: %w", lastErr)
}

func (s *Store) tryCreateJourney(ctx context.Context, j model.Journey, ref string, first model.JourneyEvent) (model.Journey, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Journey{}, err
	}
	defer tx.Rollback(ctx)
	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO kiosk_journeys (ref_code, user_id, service, handbook_id, template_id, step, status,
			started_kiosk, last_kiosk, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8, $9, $10, $10)
		RETURNING id`,
		ref, j.UserID, j.Service, j.HandbookID, j.TemplateID, j.Step, j.Status, j.StartedKiosk, j.ExpiresAt, j.CreatedAt).Scan(&id)
	if err != nil {
		return model.Journey{}, err
	}
	if err := insertEvents(ctx, tx, id, []model.JourneyEvent{first}, j.CreatedAt); err != nil {
		return model.Journey{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Journey{}, err
	}
	return s.GetJourney(ctx, id)
}

// GetJourney returns a journey including its sealed draft.
func (s *Store) GetJourney(ctx context.Context, id int64) (model.Journey, error) {
	j, err := scanJourney(s.pool.QueryRow(ctx, `SELECT `+journeyColumns+journeyFrom+` WHERE j.id = $1`, id))
	return j, notFound(err)
}

// ListJourneys returns a person's journeys from the last 90 days, newest first.
func (s *Store) ListJourneys(ctx context.Context, userID int64, since time.Time) ([]model.Journey, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+journeyColumns+journeyFrom+`
		WHERE j.user_id = $1 AND j.updated_at >= $2 AND j.status <> 'abandoned'
		ORDER BY j.updated_at DESC LIMIT 20`, userID, since)
	if err != nil {
		return nil, fmt.Errorf("list journeys: %w", err)
	}
	defer rows.Close()
	out := []model.Journey{}
	for rows.Next() {
		j, err := scanJourney(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// UpdateJourney applies one change and its log rows in a single transaction.
func (s *Store) UpdateJourney(ctx context.Context, id int64, u model.JourneyUpdate, now time.Time) (model.Journey, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Journey{}, err
	}
	defer tx.Rollback(ctx)
	if err := updateJourneyTx(ctx, tx, id, u, now); err != nil {
		return model.Journey{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Journey{}, err
	}
	return s.GetJourney(ctx, id)
}

func updateJourneyTx(ctx context.Context, tx pgx.Tx, id int64, u model.JourneyUpdate, now time.Time) error {
	tag, err := tx.Exec(ctx, `
		UPDATE kiosk_journeys SET
			step = COALESCE(NULLIF($2, ''), step),
			status = COALESCE(NULLIF($3, ''), status),
			draft = CASE WHEN $4 THEN $5 ELSE draft END,
			filled_keys = COALESCE($6, filled_keys),
			consent_at = COALESCE($7, consent_at),
			last_kiosk = COALESCE(NULLIF($8, ''), last_kiosk),
			expires_at = CASE WHEN $9::timestamptz IS NULL THEN expires_at ELSE $9 END,
			submission_id = COALESCE($10, submission_id),
			request_id = COALESCE($11, request_id),
			updated_at = $12
		WHERE id = $1`,
		id, u.Step, u.Status, u.SetDraft, u.SealedDraft, u.FilledKeys, u.ConsentAt, u.LastKiosk,
		nullTime(u.ExpiresAt), u.SubmissionID, u.RequestID, now)
	if err != nil {
		return fmt.Errorf("update journey: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return modelNotFound
	}
	return insertEvents(ctx, tx, id, u.Events, now)
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// RecordConsent stores a consent row and moves the journey on, in one transaction.
func (s *Store) RecordConsent(ctx context.Context, j model.Journey, method string, u model.JourneyUpdate, now time.Time) (model.Journey, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Journey{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		INSERT INTO kiosk_consents (journey_id, user_id, purpose, version, method, granted_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, j.ID, j.UserID, kiosk.ConsentPurpose, kiosk.ConsentVersion, method, now); err != nil {
		return model.Journey{}, fmt.Errorf("insert consent: %w", err)
	}
	if err := updateJourneyTx(ctx, tx, j.ID, u, now); err != nil {
		return model.Journey{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Journey{}, err
	}
	return s.GetJourney(ctx, j.ID)
}

// AddJourneyEvents appends log rows without changing the journey.
func (s *Store) AddJourneyEvents(ctx context.Context, journeyID int64, events []model.JourneyEvent, now time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := insertEvents(ctx, tx, journeyID, events, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE kiosk_journeys SET updated_at = $2 WHERE id = $1`, journeyID, now); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ExpireJourneys marks unfinished journeys past their retention as expired and wipes their drafts.
func (s *Store) ExpireJourneys(ctx context.Context, now time.Time) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `
		UPDATE kiosk_journeys SET status = 'expired', draft = NULL, updated_at = $1
		WHERE status IN ('active', 'paused') AND expires_at < $1
		RETURNING id, step`, now)
	if err != nil {
		return 0, fmt.Errorf("expire journeys: %w", err)
	}
	type expired struct {
		id   int64
		step string
	}
	var list []expired
	for rows.Next() {
		var e expired
		if err := rows.Scan(&e.id, &e.step); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, e)
	}
	rows.Close()
	for _, e := range list {
		if err := insertEvents(ctx, tx, e.id, []model.JourneyEvent{{Event: kiosk.StatusExpired, Step: e.step, Actor: "system"}}, now); err != nil {
			return 0, err
		}
	}
	return int64(len(list)), tx.Commit(ctx)
}

// ListAdminJourneys lists journeys for staff, newest first, optionally by status.
func (s *Store) ListAdminJourneys(ctx context.Context, status string) ([]model.AdminJourney, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+journeyColumns+`, u.phone, u.name`+journeyFrom+`
		JOIN users u ON u.id = j.user_id
		WHERE ($1 = '' OR j.status = $1)
		ORDER BY j.updated_at DESC LIMIT 200`, status)
	if err != nil {
		return nil, fmt.Errorf("list admin journeys: %w", err)
	}
	defer rows.Close()
	out := []model.AdminJourney{}
	for rows.Next() {
		var a model.AdminJourney
		j, err := scanJourney(rows, &a.UserPhone, &a.UserName)
		if err != nil {
			return nil, err
		}
		j.SealedDraft = nil
		a.Journey = j
		out = append(out, a)
	}
	return out, rows.Err()
}

// JourneyEvents returns a journey's log in order.
func (s *Store) JourneyEvents(ctx context.Context, journeyID int64) ([]model.JourneyEvent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, journey_id, kiosk, event, step, field_key, actor, input_mode, created_at
		FROM kiosk_journey_events WHERE journey_id = $1 ORDER BY id`, journeyID)
	if err != nil {
		return nil, fmt.Errorf("list journey events: %w", err)
	}
	defer rows.Close()
	out := []model.JourneyEvent{}
	for rows.Next() {
		var e model.JourneyEvent
		if err := rows.Scan(&e.ID, &e.JourneyID, &e.Kiosk, &e.Event, &e.Step, &e.FieldKey, &e.Actor, &e.InputMode, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// LogAccess records that a staff member opened a journey's record.
func (s *Store) LogAccess(ctx context.Context, staffID, journeyID int64, reason string, now time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO kiosk_access_log (staff_id, journey_id, reason, created_at) VALUES ($1, $2, $3, $4)`,
		staffID, journeyID, reason, now)
	return err
}
