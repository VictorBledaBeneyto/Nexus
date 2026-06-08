// Package message implements the message domain — create, edit, delete, react,
// thread, paginate, and full-text search.
package message

import (
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("message not found")
	ErrNotAuthor         = errors.New("only the author can modify this message")
	ErrAlreadyDeleted    = errors.New("message is already deleted")
	ErrEditWindowExpired = errors.New("edit window has expired (15 minutes)")
	ErrReactionExists    = errors.New("reaction already exists")
	ErrReactionNotFound  = errors.New("reaction not found")
)

type Message struct {
	ID             string
	ChannelID      string
	UserID         string
	Content        string
	ThreadParentID *string
	IsEdited       bool
	EditedAt       *time.Time
	IsDeleted      bool
	CreatedAt      time.Time
}

type Reaction struct {
	MessageID string
	UserID    string
	Emoji     string
}

type Attachment struct {
	ID          string
	MessageID   string
	Filename    string
	ContentType string
	SizeBytes   int64
	StorageKey  string
	URL         string
	CreatedAt   time.Time
}

// Cursor carries pagination state for keyset pagination on messages.
type Cursor struct {
	LastID        string
	LastCreatedAt time.Time
}

type Repository interface {
	Create(msg *Message) error
	FindByID(id string) (*Message, error)
	Update(msg *Message) error
	ListByChannel(channelID string, cursor *Cursor, limit int) ([]*Message, error)
	ListThreadReplies(parentID string, cursor *Cursor, limit int) ([]*Message, error)
	Search(workspaceID, query, channelID, fromUserID string, before time.Time, limit int) ([]*Message, error)

	AddReaction(r *Reaction) error
	RemoveReaction(messageID, userID, emoji string) error
	ListReactions(messageID string) ([]*Reaction, error)

	AddAttachment(a *Attachment) error
	ListAttachments(messageID string) ([]*Attachment, error)
}
