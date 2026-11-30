package store

import (
	"context"
	"fmt"

	"thaione/backend/internal/model"
)

var modelNotFound = model.ErrNotFound

const userColumns = `id, phone, name, role, created_at`

func scanUser(row interface{ Scan(...any) error }) (model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.Phone, &u.Name, &u.Role, &u.CreatedAt)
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
