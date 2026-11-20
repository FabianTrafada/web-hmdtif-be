package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInvalidCredentials dipakai login supaya handler bisa memetakan ke 401.
var ErrInvalidCredentials = errors.New("email atau password salah")

// ErrNotFound dipakai semua store modul A saat baris tidak ada.
var ErrNotFound = errors.New("data tidak ditemukan")

type User struct {
	ID       uuid.UUID  `json:"id"`
	Email    string     `json:"email"`
	Name     string     `json:"name"`
	DeptID   *uuid.UUID `json:"-"`
	DeptSlug string     `json:"dept_slug"`
	IsAdmin  bool       `json:"is_admin"`
}

const userColumns = `u.id, u.email, u.name, u.department_id, COALESCE(d.slug, ''), u.is_admin`

// Login memverifikasi password lewat crypt() pgcrypto, jadi bcrypt tidak perlu
// dependency tambahan di Go.
func Login(ctx context.Context, db *pgxpool.Pool, email, password string) (*User, error) {
	u := &User{}
	err := db.QueryRow(ctx, `
		SELECT `+userColumns+`
		FROM users u
		LEFT JOIN departments d ON d.id = u.department_id
		WHERE lower(u.email) = lower($1)
		  AND u.is_active
		  AND u.password_hash = crypt($2, u.password_hash)`,
		email, password).Scan(&u.ID, &u.Email, &u.Name, &u.DeptID, &u.DeptSlug, &u.IsAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func UserByID(ctx context.Context, db *pgxpool.Pool, id uuid.UUID) (*User, error) {
	u := &User{}
	err := db.QueryRow(ctx, `
		SELECT `+userColumns+`
		FROM users u
		LEFT JOIN departments d ON d.id = u.department_id
		WHERE u.id = $1`, id).
		Scan(&u.ID, &u.Email, &u.Name, &u.DeptID, &u.DeptSlug, &u.IsAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}
