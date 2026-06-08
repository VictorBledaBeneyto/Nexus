// Package notification handles in-app and push notification dispatch.
// The actual delivery (FCM, APNs, web-push) is stubbed here — the data model
// and routing logic are wired and real.
package notification

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

type Type string

const (
	TypeMention  Type = "mention"
	TypeReply    Type = "reply"
	TypeDM       Type = "dm"
	TypeReaction Type = "reaction"
)

type Notification struct {
	ID          string
	UserID      string
	Type        Type
	Title       string
	Body        string
	ChannelID   string
	MessageID   string
	WorkspaceID string
	IsRead      bool
	CreatedAt   time.Time
}

type Repository interface {
	Create(n *Notification) error
	ListForUser(userID string, limit, offset int) ([]*Notification, error)
	MarkRead(id, userID string) error
}

type Service struct {
	repo Repository
	log  *zap.Logger
}

func New(repo Repository, log *zap.Logger) *Service {
	return &Service{repo: repo, log: log}
}

// Dispatch creates a notification record and asynchronously sends a push
// notification to the user's registered devices.
func (s *Service) Dispatch(ctx context.Context, n *Notification) error {
	if err := s.repo.Create(n); err != nil {
		return fmt.Errorf("notification: dispatch create: %w", err)
	}

	// In production: look up the user's device tokens and call FCM / APNs.
	// Using a goroutine so the hot path (message delivery) isn't blocked.
	go func() {
		s.log.Debug("notification: dispatching push",
			zap.String("user_id", n.UserID),
			zap.String("type", string(n.Type)),
		)
	}()

	return nil
}

func (s *Service) ListForUser(ctx context.Context, userID string, limit, offset int) ([]*Notification, error) {
	ns, err := s.repo.ListForUser(userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("notification: list for user: %w", err)
	}
	return ns, nil
}

func (s *Service) MarkRead(ctx context.Context, id, userID string) error {
	if err := s.repo.MarkRead(id, userID); err != nil {
		return fmt.Errorf("notification: mark read: %w", err)
	}
	return nil
}
