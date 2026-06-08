// Package workspace implements the workspace domain — the top-level container
// for channels and members (equivalent to a Slack workspace).
package workspace

import (
	"errors"
	"time"
)

var (
	ErrNotFound      = errors.New("workspace not found")
	ErrSlugTaken     = errors.New("workspace slug already taken")
	ErrAlreadyMember = errors.New("user is already a workspace member")
	ErrNotMember     = errors.New("user is not a workspace member")
)

type Plan string

const (
	PlanFree       Plan = "free"
	PlanPro        Plan = "pro"
	PlanEnterprise Plan = "enterprise"
)

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type Workspace struct {
	ID        string
	Name      string
	Slug      string
	OwnerID   string
	Plan      Plan
	CreatedAt time.Time
}

type Member struct {
	WorkspaceID string
	UserID      string
	Role        Role
	JoinedAt    time.Time
}

type Repository interface {
	Create(ws *Workspace) error
	FindByID(id string) (*Workspace, error)
	FindBySlug(slug string) (*Workspace, error)
	AddMember(m *Member) error
	GetMember(workspaceID, userID string) (*Member, error)
	ListMembers(workspaceID string, limit, offset int) ([]*Member, error)
	IsMember(workspaceID, userID string) (bool, error)
	ListForUser(userID string) ([]*Workspace, error)
}
