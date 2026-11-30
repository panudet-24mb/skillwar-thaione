// Package seed loads the citizen handbook CSV, form templates and staff accounts.
package seed

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"thaione/backend/internal/model"
)

// Header names in service-handbook-opdc.csv.
const (
	colID       = "id"
	colMinistry = "กระทรวง"
	colAgency   = "หน่วยงาน"
	colName     = "กระบวนงาน"
	colType     = "procedure_type_name"
	colCategory = "procedure_category_name"
	colDays     = "ระยะเวลา (วัน)"
	colFee      = "ค่าธรรมเนียม"
	colDocs     = "จำนวนเอกสารหลักฐาน"
	colCriteria = "criteria"
	colUpdated  = "แก้ไขล่าสุด"
)

// maxCriteriaInSearch caps how much of the criteria text goes into search_text.
const maxCriteriaInSearch = 1500

var requiredColumns = []string{colID, colMinistry, colAgency, colName, colType, colCategory, colDays, colFee, colDocs, colCriteria, colUpdated}

// ParseResult is the outcome of reading the handbook CSV.
type ParseResult struct {
	Entries []model.HandbookEntry
	Skipped int
}

// ParseHandbook reads the OPDC handbook CSV, including quoted multi-line criteria.
// Rows that cannot be parsed are skipped and counted rather than aborting the import.
func ParseHandbook(r io.Reader) (ParseResult, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return ParseResult{}, fmt.Errorf("read handbook header: %w", err)
	}
	index, err := columnIndex(header)
	if err != nil {
		return ParseResult{}, err
	}
	var result ParseResult
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return result, nil
		}
		if err != nil || len(record) != len(header) {
			result.Skipped++
			continue
		}
		entry, ok := toEntry(record, index)
		if !ok {
			result.Skipped++
			continue
		}
		result.Entries = append(result.Entries, entry)
	}
}

func columnIndex(header []string) (map[string]int, error) {
	index := make(map[string]int, len(header))
	for i, name := range header {
		index[strings.TrimSpace(strings.TrimPrefix(name, "\ufeff"))] = i
	}
	for _, name := range requiredColumns {
		if _, ok := index[name]; !ok {
			return nil, fmt.Errorf("handbook CSV is missing column %q", name)
		}
	}
	return index, nil
}

func toEntry(record []string, index map[string]int) (model.HandbookEntry, bool) {
	get := func(col string) string { return strings.TrimSpace(record[index[col]]) }
	id, name := get(colID), get(colName)
	if id == "" || name == "" {
		return model.HandbookEntry{}, false
	}
	days, okDays := parseNumber(get(colDays))
	fee, okFee := parseNumber(get(colFee))
	docs, okDocs := parseNumber(get(colDocs))
	if !okDays || !okFee || !okDocs {
		return model.HandbookEntry{}, false
	}
	criteria := get(colCriteria)
	if criteria == "-" {
		criteria = ""
	}
	entry := model.HandbookEntry{
		ID: id, Ministry: get(colMinistry), Agency: get(colAgency), ProcedureName: name,
		ProcedureType: get(colType), Category: get(colCategory),
		Days: days, Fee: fee, DocCount: int(docs), Criteria: criteria,
		UpdatedAt: parseTime(get(colUpdated)),
	}
	entry.SearchText = BuildSearchText(entry)
	return entry, true
}

// BuildSearchText joins the searchable fields into one trigram-indexed column.
func BuildSearchText(e model.HandbookEntry) string {
	criteria := e.Criteria
	if runes := []rune(criteria); len(runes) > maxCriteriaInSearch {
		criteria = string(runes[:maxCriteriaInSearch])
	}
	return strings.Join([]string{e.ProcedureName, e.Agency, e.Ministry, e.Category, criteria}, " ")
}

// parseNumber treats an empty cell as zero.
func parseNumber(s string) (float64, bool) {
	if s == "" {
		return 0, true
	}
	n, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

var bangkok = mustLoadBangkok()

func mustLoadBangkok() *time.Location {
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return time.FixedZone("ICT", 7*3600)
	}
	return loc
}

func parseTime(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.ParseInLocation("2006-01-02T15:04:05", s, bangkok)
	if err != nil {
		return nil
	}
	return &t
}
