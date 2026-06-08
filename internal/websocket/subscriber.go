package websocket

import (
	"context"
	"encoding/json"
	"sync"

	"go.uber.org/zap"

	"github.com/vicbl/pulsar/internal/broker"
	proto "github.com/vicbl/pulsar/pkg/proto"
)

// ChannelSubscriber keeps one Redis Pub/Sub subscription per active channel.
type ChannelSubscriber struct {
	hub        *Hub
	broker     *broker.Broker
	log        *zap.Logger
	mu         sync.Mutex
	subscribed map[string]bool
}

func NewChannelSubscriber(hub *Hub, b *broker.Broker, log *zap.Logger) *ChannelSubscriber {
	return &ChannelSubscriber{hub: hub, broker: b, log: log, subscribed: make(map[string]bool)}
}

// SubscribeChannel is idempotent: only one Redis connection is opened per channel
// regardless of how many clients have joined.
func (s *ChannelSubscriber) SubscribeChannel(ctx context.Context, channelID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.subscribed[channelID] {
		return nil
	}
	topic := "pulsar:channel:" + channelID
	if err := s.broker.Subscribe(ctx, topic, s.makeHandler(channelID)); err != nil {
		return err
	}
	s.subscribed[channelID] = true
	return nil
}

func (s *ChannelSubscriber) SubscribeWorkspace(ctx context.Context, workspaceID string) error {
	topic := "pulsar:workspace:" + workspaceID
	return s.broker.Subscribe(ctx, topic, s.makeWorkspaceHandler(workspaceID))
}

func (s *ChannelSubscriber) makeHandler(channelID string) broker.Handler {
	return func(ctx context.Context, topic string, msg broker.Message) {
		var serverMsg proto.ServerMessage
		if err := json.Unmarshal(msg.Payload, &serverMsg); err != nil {
			s.log.Warn("ws subscriber: unmarshal server message",
				zap.String("topic", topic),
				zap.Error(err),
			)
			return
		}

		data, err := proto.Encode(&serverMsg)
		if err != nil {
			s.log.Error("ws subscriber: re-encode", zap.Error(err))
			return
		}

		s.hub.Broadcast(channelID, data, "")
	}
}

func (s *ChannelSubscriber) makeWorkspaceHandler(_ string) broker.Handler {
	return func(ctx context.Context, topic string, msg broker.Message) {
		var serverMsg proto.ServerMessage
		if err := json.Unmarshal(msg.Payload, &serverMsg); err != nil {
			s.log.Warn("ws subscriber: unmarshal workspace message",
				zap.String("topic", topic),
				zap.Error(err),
			)
			return
		}

		s.log.Debug("ws subscriber: workspace event",
			zap.String("topic", topic),
			zap.String("trace_id", serverMsg.TraceID),
		)
	}
}
