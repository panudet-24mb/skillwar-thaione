package store

import (
	"context"
	"encoding/json"
	"fmt"

	"thaione/backend/internal/model"
)

const templateColumns = `id, code, title, category, agency, source_url, fields`

func scanTemplate(row interface{ Scan(...any) error }) (model.FormTemplate, error) {
	var t model.FormTemplate
	var raw []byte
	if err := row.Scan(&t.ID, &t.Code, &t.Title, &t.Category, &t.Agency, &t.SourceURL, &raw); err != nil {
		return t, err
	}
	if err := json.Unmarshal(raw, &t.Fields); err != nil {
		return t, fmt.Errorf("decode form fields: %w", err)
	}
	return t, nil
}

// UpsertFormTemplate inserts or refreshes a template by code (FR5.1).
func (s *Store) UpsertFormTemplate(ctx context.Context, t model.FormTemplate) error {
	fields, err := json.Marshal(t.Fields)
	if err != nil {
		return fmt.Errorf("encode form fields: %w", err)
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO form_templates (code, title, category, agency, source_url, fields) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (code) DO UPDATE
		SET title = EXCLUDED.title, category = EXCLUDED.category, agency = EXCLUDED.agency,
		    source_url = EXCLUDED.source_url, fields = EXCLUDED.fields`,
		t.Code, t.Title, t.Category, t.Agency, t.SourceURL, fields)
	return err
}

// ListForms returns every template (FR5.2).
func (s *Store) ListForms(ctx context.Context) ([]model.FormTemplate, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+templateColumns+` FROM form_templates ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list forms: %w", err)
	}
	defer rows.Close()
	items := []model.FormTemplate{}
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

// GetForm loads a template by id.
func (s *Store) GetForm(ctx context.Context, id int64) (model.FormTemplate, error) {
	t, err := scanTemplate(s.pool.QueryRow(ctx, `SELECT `+templateColumns+` FROM form_templates WHERE id = $1`, id))
	return t, notFound(err)
}

// GetFormByCode loads a template by code (used by the assistant tools).
func (s *Store) GetFormByCode(ctx context.Context, code string) (model.FormTemplate, error) {
	t, err := scanTemplate(s.pool.QueryRow(ctx, `SELECT `+templateColumns+` FROM form_templates WHERE code = $1`, code))
	return t, notFound(err)
}

const submissionSelect = `
	SELECT s.id, s.template_id, t.title, t.code, t.category, s.user_id, s.data, s.created_at
	FROM form_submissions s JOIN form_templates t ON t.id = s.template_id`

func scanSubmission(row interface{ Scan(...any) error }) (model.Submission, error) {
	var sub model.Submission
	var raw []byte
	if err := row.Scan(&sub.ID, &sub.TemplateID, &sub.TemplateTitle, &sub.TemplateCode, &sub.TemplateCategory, &sub.UserID, &raw, &sub.CreatedAt); err != nil {
		return sub, err
	}
	if err := json.Unmarshal(raw, &sub.Data); err != nil {
		return sub, fmt.Errorf("decode submission data: %w", err)
	}
	return sub, nil
}

// CreateSubmission saves a confirmed form (FR5.4).
func (s *Store) CreateSubmission(ctx context.Context, userID, templateID int64, data model.FormData) (model.Submission, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return model.Submission{}, fmt.Errorf("encode submission: %w", err)
	}
	var id int64
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO form_submissions (template_id, user_id, data) VALUES ($1, $2, $3) RETURNING id`,
		templateID, userID, raw).Scan(&id); err != nil {
		return model.Submission{}, fmt.Errorf("insert submission: %w", err)
	}
	return s.GetSubmission(ctx, id)
}

// GetSubmission loads a submission; callers check ownership.
func (s *Store) GetSubmission(ctx context.Context, id int64) (model.Submission, error) {
	sub, err := scanSubmission(s.pool.QueryRow(ctx, submissionSelect+` WHERE s.id = $1`, id))
	return sub, notFound(err)
}

// ListSubmissions returns a user's submissions, newest first.
func (s *Store) ListSubmissions(ctx context.Context, userID int64) ([]model.Submission, error) {
	rows, err := s.pool.Query(ctx, submissionSelect+` WHERE s.user_id = $1 ORDER BY s.id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list submissions: %w", err)
	}
	defer rows.Close()
	items := []model.Submission{}
	for rows.Next() {
		sub, err := scanSubmission(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, sub)
	}
	return items, rows.Err()
}
