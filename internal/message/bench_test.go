package message_test

import (
	"testing"

	proto "github.com/vicbl/pulsar/pkg/proto"
)

// BenchmarkMessage_Serialize measures JSON encode + decode round-trip cost for
// the hot-path ServerMessage envelope.
func BenchmarkMessage_Serialize(b *testing.B) {
	msg := &proto.ServerMessage{
		MessageCreated: &proto.MessagePayload{
			ID:        "550e8400-e29b-41d4-a716-446655440000",
			ChannelID: "channel-abc-123",
			UserID:    "user-xyz-456",
			Content:   "Hello, world! This is a typical chat message.",
			CreatedAt: 1720000000,
		},
	}

	b.ResetTimer()
	b.ReportAllocs()

	for range b.N {
		data, err := proto.Encode(msg)
		if err != nil {
			b.Fatal(err)
		}
		var decoded proto.ServerMessage
		if err := proto.Decode(data, &decoded); err != nil {
			b.Fatal(err)
		}
	}
}
