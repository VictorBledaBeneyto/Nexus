// Package websocket implements the central Hub that manages all live WebSocket
// client connections and routes messages between them — no mutexes on the rooms
// map, only the Hub goroutine touches it.
package websocket

import (
	"context"
	"sync"
	"sync/atomic"

	"go.uber.org/zap"

	proto "github.com/vicbl/pulsar/pkg/proto"
)

type BroadcastMessage struct {
	ChannelID string
	Data      []byte
	// ExcludeClientID skips the originating client when echoing is unwanted.
	ExcludeClientID string
}

type RoomSubscription struct {
	ChannelID string
	Client    *Client
	Join      bool // true = join, false = leave
}

type Hub struct {
	rooms map[string]map[string]*Client

	register   chan *Client
	unregister chan *Client
	broadcast  chan *BroadcastMessage
	subscribe  chan *RoomSubscription

	log            *zap.Logger
	activeConns    atomic.Int64 // Prometheus gauge
	messageHandler MessageHandler
}

type MessageHandler interface {
	Handle(ctx context.Context, client *Client, msg *proto.ClientMessage)
}

func New(handler MessageHandler, log *zap.Logger) *Hub {
	return &Hub{
		rooms:          make(map[string]map[string]*Client),
		register:       make(chan *Client, 64),
		unregister:     make(chan *Client, 64),
		broadcast:      make(chan *BroadcastMessage, 256),
		subscribe:      make(chan *RoomSubscription, 128),
		log:            log,
		messageHandler: handler,
	}
}

// Run blocks until ctx is cancelled. Call from its own goroutine.
func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			h.drainAll()
			return

		case client := <-h.register:
			h.activeConns.Add(1)
			h.log.Info("ws: client connected",
				zap.String("client_id", client.id),
				zap.String("user_id", client.userID),
			)

		case client := <-h.unregister:
			h.removeFromAllRooms(client)
			h.activeConns.Add(-1)
			h.log.Info("ws: client disconnected",
				zap.String("client_id", client.id),
				zap.String("user_id", client.userID),
			)

		case sub := <-h.subscribe:
			if sub.Join {
				h.joinRoom(sub.ChannelID, sub.Client)
			} else {
				h.leaveRoom(sub.ChannelID, sub.Client)
			}

		case msg := <-h.broadcast:
			h.deliverToRoom(msg)
		}
	}
}

func (h *Hub) Register(c *Client)   { h.register <- c }
func (h *Hub) Unregister(c *Client) { h.unregister <- c }

func (h *Hub) Subscribe(channelID string, c *Client, join bool) {
	h.subscribe <- &RoomSubscription{ChannelID: channelID, Client: c, Join: join}
}

func (h *Hub) Broadcast(channelID string, data []byte, excludeClientID string) {
	h.broadcast <- &BroadcastMessage{
		ChannelID:       channelID,
		Data:            data,
		ExcludeClientID: excludeClientID,
	}
}

func (h *Hub) ActiveConnections() int64 { return h.activeConns.Load() }

// ─── helpers (only called from the Run goroutine — no locking needed) ────────

func (h *Hub) joinRoom(channelID string, c *Client) {
	if _, ok := h.rooms[channelID]; !ok {
		h.rooms[channelID] = make(map[string]*Client)
	}
	h.rooms[channelID][c.id] = c
	h.log.Debug("ws: client joined room",
		zap.String("channel_id", channelID),
		zap.String("client_id", c.id),
	)
}

func (h *Hub) leaveRoom(channelID string, c *Client) {
	if room, ok := h.rooms[channelID]; ok {
		delete(room, c.id)
		if len(room) == 0 {
			delete(h.rooms, channelID)
		}
	}
}

func (h *Hub) removeFromAllRooms(c *Client) {
	for channelID, room := range h.rooms {
		if _, ok := room[c.id]; ok {
			delete(room, c.id)
			if len(room) == 0 {
				delete(h.rooms, channelID)
			}
		}
	}
}

func (h *Hub) deliverToRoom(msg *BroadcastMessage) {
	room, ok := h.rooms[msg.ChannelID]
	if !ok {
		return
	}
	for id, c := range room {
		if id == msg.ExcludeClientID {
			continue
		}
		select {
		case c.send <- msg.Data:
		default:
			// the client's send buffer is full — disconnect it
			h.log.Warn("ws: send buffer full, dropping client",
				zap.String("client_id", c.id),
				zap.String("user_id", c.userID),
			)
			close(c.send)
			delete(room, id)
			h.activeConns.Add(-1)
		}
	}
}

func (h *Hub) drainAll() {
	var wg sync.WaitGroup
	for _, room := range h.rooms {
		for _, c := range room {
			wg.Add(1)
			go func(cl *Client) {
				defer wg.Done()
				cl.Close()
			}(c)
		}
	}
	wg.Wait()
}
