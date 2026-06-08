package message

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/vicbl/pulsar/internal/broker"
	"github.com/vicbl/pulsar/internal/channel"
	proto "github.com/vicbl/pulsar/pkg/proto"
)

const (
	editWindow = 15 * time.Minute
	pageLimit  = 50
)

type Service struct {
	repo       Repository
	channelSvc *channel.Service
	broker     *broker.Broker
	log        *zap.Logger
}

func NewService(repo Repository, channelSvc *channel.Service, b *broker.Broker, log *zap.Logger) *Service {
	return &Service{repo: repo, channelSvc: channelSvc, broker: b, log: log}
}

type SendInput struct {
	ChannelID      string
	UserID         string
	Content        string
	ThreadParentID string
	TraceID        string
}

// Send persists a message and fans it out via Redis Pub/Sub.
func (s *Service) Send(ctx context.Context, input SendInput) (*Message, error) {
	if len(input.Content) == 0 {
		return nil, fmt.Errorf("message service: content must not be empty")
	}

	now := time.Now().UTC()
	msg := &Message{
		ID:        uuid.NewString(),
		ChannelID: input.ChannelID,
		UserID:    input.UserID,
		Content:   input.Content,
		CreatedAt: now,
	}
	if input.ThreadParentID != "" {
		msg.ThreadParentID = &input.ThreadParentID
	}

	if err := s.repo.Create(msg); err != nil {
		return nil, fmt.Errorf("message service: send create: %w", err)
	}

	// Background: failure here is non-fatal, message is already persisted.
	go func() {
		if err := s.channelSvc.UpdateLastMessage(msg.ChannelID, msg.ID, now); err != nil {
			s.log.Warn("message service: update last message", zap.Error(err))
		}
	}()

	payload := &proto.ServerMessage{
		TraceID: input.TraceID,
		MessageCreated: &proto.MessagePayload{
			ID:        msg.ID,
			ChannelID: msg.ChannelID,
			UserID:    msg.UserID,
			Content:   msg.Content,
			CreatedAt: msg.CreatedAt.Unix(),
		},
	}

	topic := "pulsar:channel:" + input.ChannelID
	if err := s.broker.Publish(ctx, topic, input.TraceID, payload); err != nil {
		// Non-fatal: message is persisted; fan-out failure only affects real-time delivery.
		s.log.Error("message service: broker publish", zap.Error(err))
	}

	return msg, nil
}

func (s *Service) Edit(ctx context.Context, messageID, userID, newContent, traceID string) (*Message, error) {
	msg, err := s.repo.FindByID(messageID)
	if err != nil {
		return nil, fmt.Errorf("message service: edit find: %w", err)
	}
	if msg.IsDeleted {
		return nil, ErrAlreadyDeleted
	}
	if msg.UserID != userID {
		return nil, ErrNotAuthor
	}
	if time.Since(msg.CreatedAt) > editWindow {
		return nil, ErrEditWindowExpired
	}

	now := time.Now().UTC()
	msg.Content = newContent
	msg.IsEdited = true
	msg.EditedAt = &now

	if err := s.repo.Update(msg); err != nil {
		return nil, fmt.Errorf("message service: edit update: %w", err)
	}

	payload := &proto.ServerMessage{
		TraceID: traceID,
		MessageEdited: &proto.MessagePayload{
			ID:        msg.ID,
			ChannelID: msg.ChannelID,
			UserID:    msg.UserID,
			Content:   msg.Content,
			EditedAt:  now.Format(time.RFC3339),
			CreatedAt: msg.CreatedAt.Unix(),
		},
	}
	topic := "pulsar:channel:" + msg.ChannelID
	if err := s.broker.Publish(ctx, topic, traceID, payload); err != nil {
		s.log.Error("message service: edit broker publish", zap.Error(err))
	}

	return msg, nil
}

func (s *Service) Delete(ctx context.Context, messageID, userID, traceID string) error {
	msg, err := s.repo.FindByID(messageID)
	if err != nil {
		return fmt.Errorf("message service: delete find: %w", err)
	}
	if msg.IsDeleted {
		return ErrAlreadyDeleted
	}
	if msg.UserID != userID {
		return ErrNotAuthor
	}

	msg.IsDeleted = true
	if err := s.repo.Update(msg); err != nil {
		return fmt.Errorf("message service: delete update: %w", err)
	}

	payload := &proto.ServerMessage{
		TraceID: traceID,
		MessageDeleted: &proto.DeletedMessage{
			MessageID: msg.ID,
			ChannelID: msg.ChannelID,
			DeletedBy: userID,
		},
	}
	topic := "pulsar:channel:" + msg.ChannelID
	if err := s.broker.Publish(ctx, topic, traceID, payload); err != nil {
		s.log.Error("message service: delete broker publish", zap.Error(err))
	}

	return nil
}

func (s *Service) AddReaction(ctx context.Context, messageID, userID, emoji, traceID string) error {
	msg, err := s.repo.FindByID(messageID)
	if err != nil {
		return fmt.Errorf("message service: add reaction find: %w", err)
	}

	rx := &Reaction{MessageID: messageID, UserID: userID, Emoji: emoji}
	if err := s.repo.AddReaction(rx); err != nil {
		return fmt.Errorf("message service: add reaction: %w", err)
	}

	payload := &proto.ServerMessage{
		TraceID: traceID,
		ReactionAdded: &proto.ReactionEvent{
			MessageID: messageID,
			ChannelID: msg.ChannelID,
			UserID:    userID,
			Emoji:     emoji,
		},
	}
	topic := "pulsar:channel:" + msg.ChannelID
	_ = s.broker.Publish(ctx, topic, traceID, payload)
	return nil
}

func (s *Service) RemoveReaction(ctx context.Context, messageID, userID, emoji, traceID string) error {
	msg, err := s.repo.FindByID(messageID)
	if err != nil {
		return fmt.Errorf("message service: remove reaction find: %w", err)
	}

	if err := s.repo.RemoveReaction(messageID, userID, emoji); err != nil {
		return fmt.Errorf("message service: remove reaction: %w", err)
	}

	payload := &proto.ServerMessage{
		TraceID: traceID,
		ReactionRemoved: &proto.ReactionEvent{
			MessageID: messageID,
			ChannelID: msg.ChannelID,
			UserID:    userID,
			Emoji:     emoji,
		},
	}
	topic := "pulsar:channel:" + msg.ChannelID
	_ = s.broker.Publish(ctx, topic, traceID, payload)
	return nil
}

// ListByChannel returns a page of channel messages using cursor-based pagination.
func (s *Service) ListByChannel(channelID string, cursor *Cursor, limit int) ([]*Message, error) {
	if limit <= 0 || limit > pageLimit {
		limit = pageLimit
	}
	msgs, err := s.repo.ListByChannel(channelID, cursor, limit)
	if err != nil {
		return nil, fmt.Errorf("message service: list by channel: %w", err)
	}
	return msgs, nil
}

func (s *Service) ListThreadReplies(parentID string, cursor *Cursor, limit int) ([]*Message, error) {
	if limit <= 0 || limit > pageLimit {
		limit = pageLimit
	}
	msgs, err := s.repo.ListThreadReplies(parentID, cursor, limit)
	if err != nil {
		return nil, fmt.Errorf("message service: list thread replies: %w", err)
	}
	return msgs, nil
}

func (s *Service) Search(workspaceID, query, channelID, fromUserID string, before time.Time, limit int) ([]*Message, error) {
	if limit <= 0 || limit > pageLimit {
		limit = pageLimit
	}
	msgs, err := s.repo.Search(workspaceID, query, channelID, fromUserID, before, limit)
	if err != nil {
		return nil, fmt.Errorf("message service: search: %w", err)
	}
	return msgs, nil
}

// UpdateLastMessage is a forwarded call to channel.Service for the hot-path goroutine.
func (s *Service) UpdateLastMessage(channelID, messageID string, at time.Time) error {
	return s.channelSvc.UpdateLastMessage(channelID, messageID, at)
}
