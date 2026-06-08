package websocket

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/vicbl/pulsar/internal/message"
	"github.com/vicbl/pulsar/internal/presence"
	proto "github.com/vicbl/pulsar/pkg/proto"
)

type Router struct {
	messageSvc  *message.Service
	presenceSvc *presence.Service
	hub         *Hub
	subscriber  *ChannelSubscriber
	log         *zap.Logger
}

func NewRouter(messageSvc *message.Service, presenceSvc *presence.Service, hub *Hub, log *zap.Logger) *Router {
	return &Router{
		messageSvc:  messageSvc,
		presenceSvc: presenceSvc,
		hub:         hub,
		log:         log,
	}
}

// DeferredRouter breaks the Hub↔Router circular dependency: Hub is injected after both are constructed.
type DeferredRouter struct {
	Router
}

func NewDeferredRouter(messageSvc *message.Service, presenceSvc *presence.Service, log *zap.Logger) *DeferredRouter {
	return &DeferredRouter{Router{messageSvc: messageSvc, presenceSvc: presenceSvc, log: log}}
}

func (d *DeferredRouter) SetHub(h *Hub)                    { d.hub = h }
func (d *DeferredRouter) SetSubscriber(s *ChannelSubscriber) { d.subscriber = s }

func (r *Router) Handle(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	switch {
	case msg.SendMessage != nil:
		r.handleSend(ctx, client, msg)
	case msg.EditMessage != nil:
		r.handleEdit(ctx, client, msg)
	case msg.DeleteMessage != nil:
		r.handleDelete(ctx, client, msg)
	case msg.AddReaction != nil:
		r.handleAddReaction(ctx, client, msg)
	case msg.RemoveReaction != nil:
		r.handleRemoveReaction(ctx, client, msg)
	case msg.TypingStart != nil:
		r.handleTypingStart(ctx, client, msg)
	case msg.TypingStop != nil:
		r.handleTypingStop(ctx, client, msg)
	case msg.MarkRead != nil:
		r.handleMarkRead(ctx, client, msg)
	case msg.JoinChannel != nil:
		r.handleJoinChannel(ctx, client, msg)
	case msg.LeaveChannel != nil:
		r.handleLeaveChannel(ctx, client, msg)
	default:
		r.log.Debug("ws: unknown message type", zap.String("client_id", client.id))
	}
}

func (r *Router) handleSend(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	sm := msg.SendMessage
	if sm.Content == "" && len(sm.AttachmentIDs) == 0 {
		client.sendError("VALIDATION_ERROR", "content must not be empty")
		return
	}

	created, err := r.messageSvc.Send(ctx, message.SendInput{
		ChannelID:      sm.ChannelID,
		UserID:         client.userID,
		Content:        sm.Content,
		ThreadParentID: sm.ThreadParentID,
		TraceID:        msg.TraceID,
	})
	if err != nil {
		r.log.Error("ws: send message", zap.String("user_id", client.userID), zap.Error(err))
		client.sendError("SEND_ERROR", "could not send message")
		return
	}

	ack := &proto.ServerMessage{
		TraceID: msg.TraceID,
		Ack: &proto.AckPayload{
			MessageID: created.ID,
			Timestamp: time.Now().UnixMilli(),
		},
	}
	if data, err := proto.Encode(ack); err == nil {
		client.Send(data)
	}
}

func (r *Router) handleEdit(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	em := msg.EditMessage
	if _, err := r.messageSvc.Edit(ctx, em.MessageID, client.userID, em.Content, msg.TraceID); err != nil {
		r.log.Warn("ws: edit message", zap.Error(err))
		client.sendError("EDIT_ERROR", err.Error())
	}
}

func (r *Router) handleDelete(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	if err := r.messageSvc.Delete(ctx, msg.DeleteMessage.MessageID, client.userID, msg.TraceID); err != nil {
		r.log.Warn("ws: delete message", zap.Error(err))
		client.sendError("DELETE_ERROR", err.Error())
	}
}

func (r *Router) handleAddReaction(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	ar := msg.AddReaction
	if err := r.messageSvc.AddReaction(ctx, ar.MessageID, client.userID, ar.Emoji, msg.TraceID); err != nil {
		client.sendError("REACTION_ERROR", err.Error())
	}
}

func (r *Router) handleRemoveReaction(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	rr := msg.RemoveReaction
	if err := r.messageSvc.RemoveReaction(ctx, rr.MessageID, client.userID, rr.Emoji, msg.TraceID); err != nil {
		client.sendError("REACTION_ERROR", err.Error())
	}
}

func (r *Router) handleTypingStart(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	if err := r.presenceSvc.TypingStart(ctx, msg.TypingStart.ChannelID, "", client.userID); err != nil {
		r.log.Debug("ws: typing start", zap.Error(err))
	}
}

func (r *Router) handleTypingStop(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	if err := r.presenceSvc.TypingStop(ctx, msg.TypingStop.ChannelID, client.userID); err != nil {
		r.log.Debug("ws: typing stop", zap.Error(err))
	}
}

func (r *Router) handleMarkRead(_ context.Context, _ *Client, _ *proto.ClientMessage) {
	// Mark-read is fire-and-forget from the client side; REST handles persistence.
}

func (r *Router) handleJoinChannel(ctx context.Context, client *Client, msg *proto.ClientMessage) {
	channelID := msg.JoinChannel.ChannelID
	r.hub.Subscribe(channelID, client, true)

	// Ensure there is a Redis subscription for this channel so that messages
	// published by any server instance are fanned out to local WebSocket clients.
	if r.subscriber != nil {
		if err := r.subscriber.SubscribeChannel(ctx, channelID); err != nil {
			r.log.Error("ws: subscribe channel", zap.String("channel_id", channelID), zap.Error(err))
		}
	}

	resp := &proto.ServerMessage{
		TraceID: msg.TraceID,
		ChannelJoined: &proto.ChannelJoined{
			ChannelID: channelID,
		},
	}
	if data, err := proto.Encode(resp); err == nil {
		client.Send(data)
	}
}

func (r *Router) handleLeaveChannel(_ context.Context, client *Client, msg *proto.ClientMessage) {
	r.hub.Subscribe(msg.LeaveChannel.ChannelID, client, false)
}
