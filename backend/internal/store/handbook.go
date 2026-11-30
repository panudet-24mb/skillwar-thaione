package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"thaione/backend/internal/model"
)

// HandbookCount returns the number of imported handbook rows.
func (s *Store) HandbookCount(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM handbook`).Scan(&n)
	return n, err
}

// InsertHandbook bulk-loads handbook rows with COPY.
func (s *Store) InsertHandbook(ctx context.Context, entries []model.HandbookEntry) (int64, error) {
	columns := []string{"id", "ministry", "agency", "procedure_name", "procedure_type", "category",
		"days", "fee", "doc_count", "criteria", "updated_at", "search_text"}
	rows := pgx.CopyFromSlice(len(entries), func(i int) ([]any, error) {
		e := entries[i]
		return []any{e.ID, e.Ministry, e.Agency, e.ProcedureName, e.ProcedureType, e.Category,
			e.Days, e.Fee, e.DocCount, e.Criteria, e.UpdatedAt, e.SearchText}, nil
	})
	n, err := s.pool.CopyFrom(ctx, pgx.Identifier{"handbook"}, columns, rows)
	if err != nil {
		return 0, fmt.Errorf("copy handbook: %w", err)
	}
	return n, nil
}

// SearchHandbook ranks rows by trigram similarity against the query (FR3.2).
// Rows scoring below minScore are dropped so the assistant can say it is unsure (FR3.3).
func (s *Store) SearchHandbook(ctx context.Context, query string, limit int, minScore float64) ([]model.HandbookEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, ministry, agency, procedure_name, procedure_type, category,
		       days::float8, fee::float8, doc_count, criteria, updated_at, score
		FROM (
			SELECT h.*, GREATEST(word_similarity($1, procedure_name), word_similarity($1, search_text) * 0.8) AS score
			FROM handbook h
			WHERE $1 <% search_text
		) ranked
		WHERE score >= $3
		ORDER BY score DESC, length(procedure_name)
		LIMIT $2`, query, limit, minScore)
	if err != nil {
		return nil, fmt.Errorf("search handbook: %w", err)
	}
	defer rows.Close()
	var out []model.HandbookEntry
	for rows.Next() {
		var e model.HandbookEntry
		if err := rows.Scan(&e.ID, &e.Ministry, &e.Agency, &e.ProcedureName, &e.ProcedureType, &e.Category,
			&e.Days, &e.Fee, &e.DocCount, &e.Criteria, &e.UpdatedAt, &e.Score); err != nil {
			return nil, fmt.Errorf("scan handbook: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
