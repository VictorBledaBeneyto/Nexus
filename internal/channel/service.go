package channel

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
	WorkspaceID string
	Name        string
	Type        ChannelType
	Topic       string
	Description string
	CreatedBy   string
}

func (s *Service) Create(input CreateInput) (*Channel, error) {
	slug := slugify(input.Name)
	ch := &Channel{
		ID:          uuid.NewString(),
		WorkspaceID: input.WorkspaceID,
		Name:        input.Name,
		Slug:        slug,
		Type:        input.Type,
		Topic:       input.Topic,
		Description: input.Description,
		CreatedBy:   input.CreatedBy,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.Create(ch); err != nil {
		return nil, fmt.Errorf("channel service: create: %w", err)
	}

	creator := &Member{
		ChannelID:        ch.ID,
		UserID:           input.CreatedBy,
		NotificationPref: NotifAll,
		JoinedAt:         ch.CreatedAt,
	}
	if err := s.repo.AddMember(creator); err != nil {
		return nil, fmt.Errorf("channel service: add creator: %w", err)
	}

	return ch, nil
}

func (s *Service) GetByID(channelID, requesterID string) (*Channel, error) {
	ch, err := s.repo.FindByID(channelID)
	if err != nil {
		return nil, fmt.Errorf("channel service: get by id: %w", err)
	}

	if ch.Type != TypePublic {
		ok, err := s.repo.IsMember(channelID, requesterID)
		if err != nil {
			return nil, fmt.Errorf("channel service: check membership: %w", err)
		}
		if !ok {
			return nil, ErrNotMember
		}
	}
	return ch, nil
}

func (s *Service) ListForWorkspace(workspaceID, userID string) ([]*Channel, error) {
	channels, err := s.repo.ListForWorkspace(workspaceID, userID)
	if err != nil {
		return nil, fmt.Errorf("channel service: list: %w", err)
	}
	return channels, nil
}

func (s *Service) Join(channelID, userID string) error {
	ch, err := s.repo.FindByID(channelID)
	if err != nil {
		return fmt.Errorf("channel service: join find: %w", err)
	}
	if ch.Type != TypePublic {
		return ErrPrivate
	}
	if ch.IsArchived {
		return ErrArchived
	}

	m := &Member{
		ChannelID:        channelID,
		UserID:           userID,
		NotificationPref: NotifAll,
		JoinedAt:         time.Now().UTC(),
	}
	if err := s.repo.AddMember(m); err != nil {
		return fmt.Errorf("channel service: join add member: %w", err)
	}
	return nil
}

func (s *Service) Leave(channelID, userID string) error {
	if err := s.repo.RemoveMember(channelID, userID); err != nil {
		return fmt.Errorf("channel service: leave: %w", err)
	}
	return nil
}

func (s *Service) InviteMember(channelID, inviterID, targetUserID string) error {
	ok, err := s.repo.IsMember(channelID, inviterID)
	if err != nil {
		return fmt.Errorf("channel service: check inviter: %w", err)
	}
	if !ok {
		return ErrNotMember
	}

	m := &Member{
		ChannelID:        channelID,
		UserID:           targetUserID,
		NotificationPref: NotifAll,
		JoinedAt:         time.Now().UTC(),
	}
	if err := s.repo.AddMember(m); err != nil {
		return fmt.Errorf("channel service: invite member: %w", err)
	}
	return nil
}

func (s *Service) UserChannelIDs(userID string) ([]string, error) {
	members, err := s.repo.ListMembersForUser(userID)
	if err != nil {
		return nil, fmt.Errorf("channel service: user channel ids: %w", err)
	}
	ids := make([]string, len(members))
	for i, m := range members {
		ids[i] = m.ChannelID
	}
	return ids, nil
}

func (s *Service) UpdateLastRead(channelID, userID, messageID string) error {
	return s.repo.UpdateLastRead(channelID, userID, messageID)
}

func (s *Service) UpdateLastMessage(channelID, messageID string, at time.Time) error {
	return s.repo.UpdateLastMessage(channelID, messageID, at)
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
