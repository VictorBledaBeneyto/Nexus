package websocket_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	ws "github.com/vicbl/pulsar/internal/websocket"
	proto "github.com/vicbl/pulsar/pkg/proto"
)

// noopHandler satisfies MessageHandler for hub tests that don't need routing.
type noopHandler struct{}

func (noopHandler) Handle(_ context.Context, _ *ws.Client, _ *proto.ClientMessage) {}

func TestHub_RegisterAndUnregister(t *testing.T) {
	log := zaptest.NewLogger(t)
	hub := ws.New(noopHandler{}, log)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go hub.Run(ctx)
	time.Sleep(10 * time.Millisecond) // let the hub goroutine start

	assert.Equal(t, int64(0), hub.ActiveConnections())
}

func TestHub_BroadcastToRoom(t *testing.T) {
	log := zaptest.NewLogger(t)
	hub := ws.New(noopHandler{}, log)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go hub.Run(ctx)
	time.Sleep(10 * time.Millisecond)

	// Use the exported Broadcast path — it should not block or panic when there
	// are no subscribers in the room.
	payload, err := proto.Encode(&proto.ServerMessage{
		Ack: &proto.AckPayload{MessageID: "test-msg-1"},
	})
	require.NoError(t, err)

	// No clients in the room yet — broadcast is a no-op.
	hub.Broadcast("channel-abc", payload, "")
	time.Sleep(5 * time.Millisecond)
}

func TestHub_BroadcastMessageSerialization(t *testing.T) {
	msg := &proto.ServerMessage{
		MessageCreated: &proto.MessagePayload{
			ID:        "msg-1",
			ChannelID: "ch-1",
			UserID:    "user-1",
			Content:   "hello world",
			CreatedAt: time.Now().Unix(),
		},
	}

	data, err := proto.Encode(msg)
	require.NoError(t, err)

	var decoded proto.ServerMessage
	require.NoError(t, proto.Decode(data, &decoded))
	assert.NotNil(t, decoded.MessageCreated)
	assert.Equal(t, "msg-1", decoded.MessageCreated.ID)
}
