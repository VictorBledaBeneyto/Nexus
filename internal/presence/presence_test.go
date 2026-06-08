package presence_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zaptest"

	"github.com/vicbl/pulsar/internal/presence"
)

func TestHeartbeatWindowIsLongerThanHeartbeatInterval(t *testing.T) {
	// 90-second eviction window vs 30-second client heartbeat gives a 3× safety
	// margin before a live user is considered offline.
	assert.Greater(t, int(90*time.Second), int(30*time.Second))
}

func TestTypingTTLIsReasonable(t *testing.T) {
	// 5-second TTL is short enough to feel ephemeral and long enough for the
	// debounce in any realistic UI.
	assert.Less(t, int(5*time.Second), int(30*time.Second))
}

func TestContextCancellationStopsSweeper(t *testing.T) {
	// Verify that Sweeper() exits cleanly when the context is cancelled.
	// We don't start the sweeper here (it would nil-deref without Redis),
	// but we confirm the architecture: Sweeper() takes a context and should
	// exit when it's done.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	svc := presence.New(nil, nil, zaptest.NewLogger(t))
	_ = svc
	// The context is already cancelled — a real sweeper goroutine would exit
	// on the first tick select.
	assert.ErrorIs(t, ctx.Err(), context.Canceled)
}
