// Package repository provides the PostgreSQL implementation of user.Repository.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vicbl/pulsar/internal/user"
)

const dbTimeout = 3 * time.Second

// Postgres implements user.Repository against a pgxpool connection pool.
type Postgres struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

// Create inserts a new user row. Callers must ensure the password hash is set.
func (r *Postgres) Create(u *user.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		INSERT INTO users (id, email, username, display_name, avatar_url, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(ctx, q,
		u.ID, u.Email, u.Username, u.DisplayName, u.AvatarURL, u.PasswordHash,
		u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			msg := err.Error()
			if containsStr(msg, "users_email_key") {
				return user.ErrEmailTaken
			}
			if containsStr(msg, "users_username_key") {
				return user.ErrUsernameTaken
			}
		}
		return fmt.Errorf("user repo: create: %w", err)
	}
	return nil
}

func (r *Postgres) FindByID(id string) (*user.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT id, email, username, display_name, avatar_url, password_hash,
		       created_at, updated_at, last_seen_at
		FROM users WHERE id = $1`

	row := r.db.QueryRow(ctx, q, id)
	return scanUser(row)
}

func (r *Postgres) FindByEmail(email string) (*user.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT id, email, username, display_name, avatar_url, password_hash,
		       created_at, updated_at, last_seen_at
		FROM users WHERE email = $1`

	row := r.db.QueryRow(ctx, q, email)
	return scanUser(row)
}

func (r *Postgres) FindByUsername(username string) (*user.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT id, email, username, display_name, avatar_url, password_hash,
		       created_at, updated_at, last_seen_at
		FROM users WHERE username = $1`

	row := r.db.QueryRow(ctx, q, username)
	return scanUser(row)
}

func (r *Postgres) UpdateLastSeen(id string, t time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `UPDATE users SET last_seen_at = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, q, t, t, id)
	if err != nil {
		return fmt.Errorf("user repo: update last seen: %w", err)
	}
	return nil
}

func scanUser(row pgx.Row) (*user.User, error) {
	var u user.User
	err := row.Scan(
		&u.ID, &u.Email, &u.Username, &u.DisplayName, &u.AvatarURL, &u.PasswordHash,
		&u.CreatedAt, &u.UpdatedAt, &u.LastSeenAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, user.ErrNotFound
		}
		return nil, fmt.Errorf("user repo: scan: %w", err)
	}
	return &u, nil
}

func isUniqueViolation(err error) bool {
	return containsStr(err.Error(), "23505")
}

func containsStr(s, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
