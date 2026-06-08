package websocket_test

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap/zaptest"

	ws "github.com/vicbl/pulsar/internal/websocket"
	proto "github.com/vicbl/pulsar/pkg/proto"
)

// BenchmarkHub_Broadcast measures the throughput of the Hub's broadcast path
// when there are no clients subscribed (pure channel overhead).
func BenchmarkHub_Broadcast(b *testing.B) {
	log := zaptest.NewLogger(b)
	hub := ws.New(noopHandler{}, log)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go hub.Run(ctx)
	time.Sleep(10 * time.Millisecond)

	payload, _ := proto.Encode(&proto.ServerMessage{
		MessageCreated: &proto.MessagePayload{
			ID:      "msg-bench",
			Content: "benchmark message payload",
		},
	})

	b.ResetTimer()
	b.ReportAllocs()

	for range b.N {
		hub.Broadcast("bench-channel", payload, "")
	}
}
