// Package repository provides the PostgreSQL implementation of workspace.Repository.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vicbl/pulsar/internal/workspace"
)

const dbTimeout = 3 * time.Second

// Postgres implements workspace.Repository.
type Postgres struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (r *Postgres) Create(ws *workspace.Workspace) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		INSERT INTO workspaces (id, name, slug, owner_id, plan, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(ctx, q, ws.ID, ws.Name, ws.Slug, ws.OwnerID, ws.Plan, ws.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return workspace.ErrSlugTaken
		}
		return fmt.Errorf("workspace repo: create: %w", err)
	}
	return nil
}

func (r *Postgres) FindByID(id string) (*workspace.Workspace, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `SELECT id, name, slug, owner_id, plan, created_at FROM workspaces WHERE id = $1`
	row := r.db.QueryRow(ctx, q, id)
	return scanWorkspace(row)
}

func (r *Postgres) FindBySlug(slug string) (*workspace.Workspace, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `SELECT id, name, slug, owner_id, plan, created_at FROM workspaces WHERE slug = $1`
	row := r.db.QueryRow(ctx, q, slug)
	return scanWorkspace(row)
}

func (r *Postgres) AddMember(m *workspace.Member) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		INSERT INTO workspace_members (workspace_id, user_id, role, joined_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (workspace_id, user_id) DO NOTHING`

	tag, err := r.db.Exec(ctx, q, m.WorkspaceID, m.UserID, m.Role, m.JoinedAt)
	if err != nil {
		return fmt.Errorf("workspace repo: add member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return workspace.ErrAlreadyMember
	}
	return nil
}

func (r *Postgres) GetMember(workspaceID, userID string) (*workspace.Member, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT workspace_id, user_id, role, joined_at
		FROM workspace_members WHERE workspace_id = $1 AND user_id = $2`

	row := r.db.QueryRow(ctx, q, workspaceID, userID)
	return scanMember(row)
}

func (r *Postgres) ListMembers(workspaceID string, limit, offset int) ([]*workspace.Member, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT workspace_id, user_id, role, joined_at
		FROM workspace_members WHERE workspace_id = $1
		ORDER BY joined_at ASC LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, q, workspaceID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("workspace repo: list members: %w", err)
	}
	defer rows.Close()

	var members []*workspace.Member
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *Postgres) IsMember(workspaceID, userID string) (bool, error) {
	_, err := r.GetMember(workspaceID, userID)
	if err != nil {
		if errors.Is(err, workspace.ErrNotMember) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func scanWorkspace(row pgx.Row) (*workspace.Workspace, error) {
	var ws workspace.Workspace
	err := row.Scan(&ws.ID, &ws.Name, &ws.Slug, &ws.OwnerID, &ws.Plan, &ws.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, workspace.ErrNotFound
		}
		return nil, fmt.Errorf("workspace repo: scan: %w", err)
	}
	return &ws, nil
}

func scanMember(row pgx.Row) (*workspace.Member, error) {
	var m workspace.Member
	err := row.Scan(&m.WorkspaceID, &m.UserID, &m.Role, &m.JoinedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, workspace.ErrNotMember
		}
		return nil, fmt.Errorf("workspace repo: scan member: %w", err)
	}
	return &m, nil
}

func (r *Postgres) ListForUser(userID string) ([]*workspace.Workspace, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT w.id, w.name, w.slug, w.owner_id, w.plan, w.created_at
		FROM workspaces w
		JOIN workspace_members wm ON wm.workspace_id = w.id
		WHERE wm.user_id = $1
		ORDER BY w.created_at ASC`

	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("workspace repo: list for user: %w", err)
	}
	defer rows.Close()

	var wss []*workspace.Workspace
	for rows.Next() {
		ws, err := scanWorkspace(rows)
		if err != nil {
			return nil, err
		}
		wss = append(wss, ws)
	}
	return wss, rows.Err()
}

func isUniqueViolation(err error) bool {
	return containsStr(err.Error(), "23505")
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
