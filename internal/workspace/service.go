package workspace

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type CreateInput struct {
	Name    string
	OwnerID string
}

func (s *Service) Create(input CreateInput) (*Workspace, error) {
	slug := slugify(input.Name)
	ws := &Workspace{
		ID:        uuid.NewString(),
		Name:      input.Name,
		Slug:      slug,
		OwnerID:   input.OwnerID,
		Plan:      PlanFree,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repo.Create(ws); err != nil {
		return nil, fmt.Errorf("workspace service: create: %w", err)
	}

	owner := &Member{
		WorkspaceID: ws.ID,
		UserID:      input.OwnerID,
		Role:        RoleOwner,
		JoinedAt:    ws.CreatedAt,
	}
	if err := s.repo.AddMember(owner); err != nil {
		return nil, fmt.Errorf("workspace service: add owner: %w", err)
	}

	return ws, nil
}

func (s *Service) GetByID(workspaceID, requesterID string) (*Workspace, error) {
	ws, err := s.repo.FindByID(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("workspace service: get by id: %w", err)
	}

	ok, err := s.repo.IsMember(workspaceID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("workspace service: check membership: %w", err)
	}
	if !ok {
		return nil, ErrNotMember
	}
	return ws, nil
}

func (s *Service) InviteMember(workspaceID, inviterID, targetUserID string) error {
	ok, err := s.repo.IsMember(workspaceID, inviterID)
	if err != nil {
		return fmt.Errorf("workspace service: check inviter: %w", err)
	}
	if !ok {
		return ErrNotMember
	}

	m := &Member{
		WorkspaceID: workspaceID,
		UserID:      targetUserID,
		Role:        RoleMember,
		JoinedAt:    time.Now().UTC(),
	}
	if err := s.repo.AddMember(m); err != nil {
		return fmt.Errorf("workspace service: invite member: %w", err)
	}
	return nil
}

func (s *Service) ListMembers(workspaceID, requesterID string, limit, offset int) ([]*Member, error) {
	ok, err := s.repo.IsMember(workspaceID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("workspace service: check membership: %w", err)
	}
	if !ok {
		return nil, ErrNotMember
	}

	members, err := s.repo.ListMembers(workspaceID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("workspace service: list members: %w", err)
	}
	return members, nil
}

func (s *Service) ListForUser(userID string) ([]*Workspace, error) {
	wss, err := s.repo.ListForUser(userID)
	if err != nil {
		return nil, fmt.Errorf("workspace service: list for user: %w", err)
	}
	return wss, nil
}

func slugify(name string) string {
	s := strings.ToLower(name)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
