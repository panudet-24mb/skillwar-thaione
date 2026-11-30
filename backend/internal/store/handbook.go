package store

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode"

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

// SearchHandbook ranks rows by trigram coverage of the query (FR3.2) and drops
// rows under minScore so the assistant can say it is unsure (FR3.3).
//
// Thai has no spaces, so pg_trgm treats a whole sentence as one word and its
// word_similarity ranks poorly; computing coverage in SQL took 0.5 to 1.9 s.
// The same trigram coverage runs here over an in-memory index loaded once from
// the handbook table (4,429 rows).
func (s *Store) SearchHandbook(ctx context.Context, query string, limit int, minScore float64) ([]model.HandbookEntry, error) {
	idx, err := s.handbookIndex(ctx)
	if err != nil {
		return nil, err
	}
	return idx.Search(query, limit, minScore), nil
}

func (s *Store) handbookIndex(ctx context.Context) (*HandbookIndex, error) {
	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	if s.index != nil {
		return s.index, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, ministry, agency, procedure_name, procedure_type, category,
		       days::float8, fee::float8, doc_count, criteria, updated_at
		FROM handbook`)
	if err != nil {
		return nil, fmt.Errorf("load handbook: %w", err)
	}
	defer rows.Close()
	var entries []model.HandbookEntry
	for rows.Next() {
		var e model.HandbookEntry
		if err := rows.Scan(&e.ID, &e.Ministry, &e.Agency, &e.ProcedureName, &e.ProcedureType, &e.Category,
			&e.Days, &e.Fee, &e.DocCount, &e.Criteria, &e.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan handbook: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return NewHandbookIndex(nil), nil // do not cache an empty table; seed may still run
	}
	s.index = NewHandbookIndex(entries)
	return s.index, nil
}

// HandbookIndex is an in-memory trigram index over procedure names and agencies.
type HandbookIndex struct {
	entries []model.HandbookEntry
	names   []map[string]struct{}
	full    []map[string]struct{}
}

// NewHandbookIndex precomputes trigram sets.
func NewHandbookIndex(entries []model.HandbookEntry) *HandbookIndex {
	idx := &HandbookIndex{entries: entries}
	for _, e := range entries {
		idx.names = append(idx.names, Trigrams(e.ProcedureName))
		idx.full = append(idx.full, Trigrams(e.ProcedureName+" "+e.Agency+" "+e.Category))
	}
	return idx
}

// Search returns up to limit entries whose score is at least minScore, best first.
// Score is the share of query trigrams found in the name (or 0.9 times in name+agency+category).
func (idx *HandbookIndex) Search(query string, limit int, minScore float64) []model.HandbookEntry {
	q := Trigrams(query)
	if len(q) == 0 {
		return nil
	}
	var hits []model.HandbookEntry
	for i, e := range idx.entries {
		score := max(coverage(q, idx.names[i]), 0.9*coverage(q, idx.full[i]))
		if score >= minScore {
			e.Score = score
			hits = append(hits, e)
		}
	}
	sort.SliceStable(hits, func(a, b int) bool {
		if hits[a].Score != hits[b].Score {
			return hits[a].Score > hits[b].Score
		}
		return len(hits[a].ProcedureName) < len(hits[b].ProcedureName)
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

func coverage(q, doc map[string]struct{}) float64 {
	found := 0
	for t := range q {
		if _, ok := doc[t]; ok {
			found++
		}
	}
	return float64(found) / float64(len(q))
}

// Trigrams splits text into words of letters, marks and digits and returns
// pg_trgm-style padded character trigrams.
func Trigrams(text string) map[string]struct{} {
	set := map[string]struct{}{}
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r))
	})
	for _, w := range words {
		runes := []rune("  " + w + " ")
		for i := 0; i+3 <= len(runes); i++ {
			set[string(runes[i:i+3])] = struct{}{}
		}
	}
	return set
}
