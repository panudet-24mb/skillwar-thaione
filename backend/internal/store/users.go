package store

import (
	"context"
	"fmt"

	"thaione/backend/internal/model"
)

var modelNotFound = model.ErrNotFound

// phone is NULL for users who signed up by scanning their ID card.
const userColumns = `id, COALESCE(phone, ''), name, name_en, role, national_id_enc, created_at`

func scanUser(row interface{ Scan(...any) error }) (model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.Phone, &u.Name, &u.NameEn, &u.Role, &u.NationalIDSealed, &u.CreatedAt)
	return u, err
}

// LoginUser creates the user on first login and updates the name when one is given (FR2.1).
func (s *Store) LoginUser(ctx context.Context, phone, name string) (model.User, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO users (phone, name) VALUES ($1, $2)
		ON CONFLICT (phone) DO UPDATE
		SET name = CASE WHEN EXCLUDED.name <> '' THEN EXCLUDED.name ELSE users.name END
		RETURNING `+userColumns, phone, name)
	u, err := scanUser(row)
	if err != nil {
		return model.User{}, fmt.Errorf("login user: %w", err)
	}
	return u, nil
}

// LoginByNationalID finds the user by the national ID HMAC, or registers them.
// sealed is stored only on first sign-up. The names are the ones the person just confirmed
// on screen, so they replace the stored names (an earlier scan may have been misread);
// an empty name keeps the stored one.
func (s *Store) LoginByNationalID(ctx context.Context, lookup, sealed, name, nameEn string) (model.User, bool, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO users (national_id_hmac, national_id_enc, name, name_en) VALUES ($1, $2, $3, $4)
		ON CONFLICT (national_id_hmac) DO UPDATE
		SET name = CASE WHEN EXCLUDED.name <> '' THEN EXCLUDED.name ELSE users.name END,
		    name_en = CASE WHEN EXCLUDED.name_en <> '' THEN EXCLUDED.name_en ELSE users.name_en END
		RETURNING `+userColumns+`, (xmax = 0)`, lookup, sealed, name, nameEn)
	var u model.User
	var created bool
	err := row.Scan(&u.ID, &u.Phone, &u.Name, &u.NameEn, &u.Role, &u.NationalIDSealed, &u.CreatedAt, &created)
	if err != nil {
		return model.User{}, false, fmt.Errorf("login by national id: %w", err)
	}
	return u, created, nil
}

// FindByNationalID returns the user with this national ID HMAC, or model.ErrNotFound.
func (s *Store) FindByNationalID(ctx context.Context, lookup string) (model.User, error) {
	u, err := scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE national_id_hmac = $1`, lookup))
	if err != nil {
		return model.User{}, notFound(err)
	}
	return u, nil
}

// GetUser loads a user by id.
func (s *Store) GetUser(ctx context.Context, id int64) (model.User, error) {
	u, err := scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id))
	if err != nil {
		return model.User{}, notFound(err)
	}
	return u, nil
}

// EnsureStaff creates or promotes a staff account (FR2.3).
func (s *Store) EnsureStaff(ctx context.Context, phone string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO users (phone, role) VALUES ($1, 'staff')
		ON CONFLICT (phone) DO UPDATE SET role = 'staff'`, phone)
	return err
}
