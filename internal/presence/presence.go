// Package presence tracks online/offline status and typing indicators using
// Redis sorted sets and ephemeral keys.
package presence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/vicbl/pulsar/internal/broker"
	proto "github.com/vicbl/pulsar/pkg/proto"
)

const (
	presenceKeyPrefix = "pulsar:presence:"
	typingKeyPrefix   = "pulsar:typing:"
	heartbeatWindow   = 90 * time.Second
	typingTTL         = 5 * time.Second
	sweepInterval     = 60 * time.Second
	redisTimeout      = 500 * time.Millisecond
)

type Service struct {
	rdb    *redis.Client
	broker *broker.Broker
	log    *zap.Logger
}

func New(rdb *redis.Client, b *broker.Broker, log *zap.Logger) *Service {
	return &Service{rdb: rdb, broker: b, log: log}
}

func (s *Service) Connect(ctx context.Context, workspaceID, userID string) error {
	key := presenceKeyPrefix + workspaceID
	opCtx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	if err := s.rdb.ZAdd(opCtx, key, redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: userID,
	}).Err(); err != nil {
		return fmt.Errorf("presence: connect zadd: %w", err)
	}

	return s.publishStatus(ctx, workspaceID, userID, proto.PresenceStatusOnline)
}

// Heartbeat refreshes the score; clients must call this every ~30 s or the
// sweeper will evict them after heartbeatWindow (90 s).
func (s *Service) Heartbeat(ctx context.Context, workspaceID, userID string) error {
	key := presenceKeyPrefix + workspaceID
	opCtx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	if err := s.rdb.ZAdd(opCtx, key, redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: userID,
	}).Err(); err != nil {
		return fmt.Errorf("presence: heartbeat zadd: %w", err)
	}
	return nil
}

func (s *Service) Disconnect(ctx context.Context, workspaceID, userID string) error {
	key := presenceKeyPrefix + workspaceID
	opCtx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	if err := s.rdb.ZRem(opCtx, key, userID).Err(); err != nil && !errors.Is(err, redis.Nil) {
		return fmt.Errorf("presence: disconnect zrem: %w", err)
	}

	return s.publishStatus(ctx, workspaceID, userID, proto.PresenceStatusOffline)
}

func (s *Service) OnlineUsers(ctx context.Context, workspaceID string) ([]string, error) {
	key := presenceKeyPrefix + workspaceID
	opCtx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	minScore := float64(time.Now().Unix()) - heartbeatWindow.Seconds()
	ids, err := s.rdb.ZRangeByScore(opCtx, key, &redis.ZRangeBy{
		Min: fmt.Sprintf("%f", minScore),
		Max: "+inf",
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("presence: online users: %w", err)
	}
	return ids, nil
}

func (s *Service) TypingStart(ctx context.Context, channelID, workspaceID, userID string) error {
	key := fmt.Sprintf("%s%s:%s", typingKeyPrefix, channelID, userID)
	opCtx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	if err := s.rdb.Set(opCtx, key, 1, typingTTL).Err(); err != nil {
		return fmt.Errorf("presence: typing start: %w", err)
	}

	topic := "pulsar:channel:" + channelID
	return s.broker.Publish(ctx, topic, "", &proto.ServerMessage{
		TypingIndicator: &proto.TypingIndicator{
			UserID:    userID,
			ChannelID: channelID,
			IsTyping:  true,
		},
	})
}

func (s *Service) TypingStop(ctx context.Context, channelID, userID string) error {
	key := fmt.Sprintf("%s%s:%s", typingKeyPrefix, channelID, userID)
	opCtx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	if err := s.rdb.Del(opCtx, key).Err(); err != nil && !errors.Is(err, redis.Nil) {
		return fmt.Errorf("presence: typing stop: %w", err)
	}

	topic := "pulsar:channel:" + channelID
	return s.broker.Publish(ctx, topic, "", &proto.ServerMessage{
		TypingIndicator: &proto.TypingIndicator{
			UserID:    userID,
			ChannelID: channelID,
			IsTyping:  false,
		},
	})
}

func (s *Service) Sweeper(ctx context.Context, workspaceID string) {
	go func() {
		ticker := time.NewTicker(sweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.sweep(ctx, workspaceID)
			}
		}
	}()
}

func (s *Service) sweep(ctx context.Context, workspaceID string) {
	key := presenceKeyPrefix + workspaceID
	cutoff := float64(time.Now().Unix()) - heartbeatWindow.Seconds()

	opCtx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	// Read stale members first so we can broadcast offline before removing them.
	stale, err := s.rdb.ZRangeByScore(opCtx, key, &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%f", cutoff),
	}).Result()
	if err != nil {
		s.log.Warn("presence: sweep range", zap.Error(err))
		return
	}

	if len(stale) == 0 {
		return
	}

	for _, userID := range stale {
		if err := s.publishStatus(ctx, workspaceID, userID, proto.PresenceStatusOffline); err != nil {
			s.log.Warn("presence: sweep publish offline", zap.String("user_id", userID), zap.Error(err))
		}
	}

	members := make([]any, len(stale))
	for i, id := range stale {
		members[i] = id
	}

	opCtx2, cancel2 := context.WithTimeout(ctx, redisTimeout)
	defer cancel2()

	if err := s.rdb.ZRem(opCtx2, key, members...).Err(); err != nil {
		s.log.Warn("presence: sweep zrem", zap.Error(err))
	}
}

func (s *Service) publishStatus(ctx context.Context, workspaceID, userID string, status proto.PresenceStatus) error {
	topic := "pulsar:workspace:" + workspaceID
	return s.broker.Publish(ctx, topic, "", &proto.ServerMessage{
		PresenceUpdate: &proto.PresenceUpdate{
			UserID:      userID,
			WorkspaceID: workspaceID,
			Status:      status,
		},
	})
}
