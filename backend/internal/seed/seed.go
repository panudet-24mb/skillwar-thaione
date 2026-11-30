package seed

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"thaione/backend/internal/forms"
	"thaione/backend/internal/model"
)

// Store is the subset of persistence the seeder needs.
type Store interface {
	HandbookCount(ctx context.Context) (int, error)
	InsertHandbook(ctx context.Context, entries []model.HandbookEntry) (int64, error)
	UpsertFormTemplate(ctx context.Context, t model.FormTemplate) error
	EnsureStaff(ctx context.Context, phone string) error
}

// Run seeds the handbook (only when empty), the form templates and the staff accounts.
func Run(ctx context.Context, st Store, csvPath string, staffPhones []string, log *slog.Logger) error {
	if err := seedHandbook(ctx, st, csvPath, log); err != nil {
		return err
	}
	for _, t := range forms.Templates() {
		if err := st.UpsertFormTemplate(ctx, t); err != nil {
			return fmt.Errorf("seed form template %s: %w", t.Code, err)
		}
	}
	for _, phone := range staffPhones {
		if err := st.EnsureStaff(ctx, phone); err != nil {
			return fmt.Errorf("seed staff %s: %w", phone, err)
		}
	}
	log.Info("seed complete", "form_templates", len(forms.Templates()), "staff_accounts", len(staffPhones))
	return nil
}

func seedHandbook(ctx context.Context, st Store, csvPath string, log *slog.Logger) error {
	count, err := st.HandbookCount(ctx)
	if err != nil {
		return fmt.Errorf("count handbook: %w", err)
	}
	if count > 0 {
		log.Info("handbook already seeded", "rows", count)
		return nil
	}
	f, err := os.Open(csvPath)
	if err != nil {
		return fmt.Errorf("open handbook CSV (HANDBOOK_CSV=%s): %w", csvPath, err)
	}
	defer f.Close()
	parsed, err := ParseHandbook(f)
	if err != nil {
		return err
	}
	imported, err := st.InsertHandbook(ctx, parsed.Entries)
	if err != nil {
		return fmt.Errorf("insert handbook: %w", err)
	}
	log.Info("handbook imported", "imported", imported, "skipped", parsed.Skipped, "path", csvPath)
	return nil
}
