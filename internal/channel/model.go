// Package channel implements the channel domain — public, private, and DM channels.
package channel

import (
	"errors"
	"time"
)

var (
	ErrNotFound      = errors.New("channel not found")
	ErrAlreadyMember = errors.New("user is already a channel member")
	ErrNotMember     = errors.New("user is not a channel member")
	ErrArchived      = errors.New("channel is archived")
	ErrPrivate       = errors.New("cannot self-join a private channel")
)

// ChannelType distinguishes visibility and DM semantics.
type ChannelType string

const (
	TypePublic  ChannelType = "public"
	TypePrivate ChannelType = "private"
	TypeDM      ChannelType = "dm"
)

type NotificationPref string

const (
	NotifAll      NotificationPref = "all"
	NotifMentions NotificationPref = "mentions"
	NotifNone     NotificationPref = "none"
)

type Channel struct {
	ID             string
	WorkspaceID    string
	Name           string
	Slug           string
	Type           ChannelType
	Topic          string
	Description    string
	CreatedBy      string
	LastMessageID  *string
	LastActivityAt *time.Time
	IsArchived     bool
	CreatedAt      time.Time
}

type Member struct {
	ChannelID          string
	UserID             string
	LastReadMessageID  *string
	NotificationPref   NotificationPref
	JoinedAt           time.Time
}

type Repository interface {
	Create(ch *Channel) error
	FindByID(id string) (*Channel, error)
	ListForWorkspace(workspaceID, userID string) ([]*Channel, error)
	AddMember(m *Member) error
	RemoveMember(channelID, userID string) error
	GetMember(channelID, userID string) (*Member, error)
	IsMember(channelID, userID string) (bool, error)
	ListMembersForUser(userID string) ([]*Member, error)
	UpdateLastMessage(channelID, messageID string, at time.Time) error
	UpdateLastRead(channelID, userID, messageID string) error
}
