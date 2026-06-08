// Package broker wraps Redis Pub/Sub to provide a typed fan-out mechanism
// that decouples message publishing from WebSocket delivery.
package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const redisOpTimeout = 500 * time.Millisecond

type Message struct {
	TraceID string          `json:"trace_id,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

type Handler func(ctx context.Context, topic string, msg Message)

// Broker keeps at most one Redis subscription per topic regardless of how many
// local handlers are registered — avoids duplicate connections per instance.
type Broker struct {
	rdb    *redis.Client
	log    *zap.Logger
	mu     sync.Mutex
	subs   map[string]*subscription
}

type subscription struct {
	pubsub   *redis.PubSub
	handlers []Handler
	cancel   context.CancelFunc
}

func New(rdb *redis.Client, log *zap.Logger) *Broker {
	return &Broker{
		rdb:  rdb,
		log:  log,
		subs: make(map[string]*subscription),
	}
}

func (b *Broker) Publish(ctx context.Context, topic string, traceID string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("broker: marshal payload: %w", err)
	}

	env := Message{TraceID: traceID, Payload: data}
	envData, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("broker: marshal envelope: %w", err)
	}

	opCtx, cancel := context.WithTimeout(ctx, redisOpTimeout)
	defer cancel()

	if err := b.rdb.Publish(opCtx, topic, envData).Err(); err != nil {
		return fmt.Errorf("broker: redis publish %s: %w", topic, err)
	}
	return nil
}

// Subscribe appends handler to an existing subscription if one exists, otherwise
// opens a new Redis PubSub — one goroutine per topic per instance.
func (b *Broker) Subscribe(ctx context.Context, topic string, handler Handler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if sub, ok := b.subs[topic]; ok {
		sub.handlers = append(sub.handlers, handler)
		return nil
	}

	pubsub := b.rdb.Subscribe(ctx, topic)
	// Receive confirms the subscription was accepted by Redis before we return.
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return fmt.Errorf("broker: subscribe %s: %w", topic, err)
	}

	subCtx, cancel := context.WithCancel(ctx)
	sub := &subscription{
		pubsub:   pubsub,
		handlers: []Handler{handler},
		cancel:   cancel,
	}
	b.subs[topic] = sub

	go b.receiveLoop(subCtx, topic, sub)
	return nil
}

func (b *Broker) Unsubscribe(topic string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	sub, ok := b.subs[topic]
	if !ok {
		return
	}
	sub.cancel()
	_ = sub.pubsub.Close()
	delete(b.subs, topic)
}

func (b *Broker) Close() {
	b.mu.Lock()
	topics := make([]string, 0, len(b.subs))
	for t := range b.subs {
		topics = append(topics, t)
	}
	b.mu.Unlock()

	for _, t := range topics {
		b.Unsubscribe(t)
	}
}

func (b *Broker) receiveLoop(ctx context.Context, topic string, sub *subscription) {
	ch := sub.pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case redisMsg, ok := <-ch:
			if !ok {
				return
			}
			var env Message
			if err := json.Unmarshal([]byte(redisMsg.Payload), &env); err != nil {
				b.log.Warn("broker: unmarshal message", zap.String("topic", topic), zap.Error(err))
				continue
			}

			b.mu.Lock()
			handlers := make([]Handler, len(sub.handlers))
			copy(handlers, sub.handlers)
			b.mu.Unlock()

			for _, h := range handlers {
				h(ctx, topic, env)
			}
		}
	}
}
