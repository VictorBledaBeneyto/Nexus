package websocket

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	gorilla "github.com/gorilla/websocket"
	"go.uber.org/zap"

	proto "github.com/vicbl/pulsar/pkg/proto"
)

const (
	sendBufferSize  = 256
	writeWait       = 10 * time.Second
	pongWait        = 60 * time.Second
	pingPeriod      = (pongWait * 9) / 10
	maxMessageBytes = 512 * 1024 // 512 KB frame limit
)

type Client struct {
	id     string
	userID string

	conn *gorilla.Conn
	hub  *Hub

	// send is the outbound queue — Hub writes, writePump drains.
	send chan []byte

	once sync.Once
	log  *zap.Logger
}

func NewClient(conn *gorilla.Conn, userID string, hub *Hub, log *zap.Logger) *Client {
	return &Client{
		id:     uuid.NewString(),
		userID: userID,
		conn:   conn,
		hub:    hub,
		send:   make(chan []byte, sendBufferSize),
		log:    log,
	}
}

func (c *Client) ID() string     { return c.id }
func (c *Client) UserID() string { return c.userID }

// Send returns false when the buffer is full — caller should treat that as a disconnect.
func (c *Client) Send(data []byte) bool {
	select {
	case c.send <- data:
		return true
	default:
		return false
	}
}

// Close closes the send channel exactly once — sync.Once prevents double-close panics.
func (c *Client) Close() {
	c.once.Do(func() { close(c.send) })
}

// Run blocks until the connection closes. Call from the HTTP handler goroutine.
func (c *Client) Run(ctx context.Context) {
	c.hub.Register(c)
	defer c.hub.Unregister(c)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		c.writePump()
	}()

	go func() {
		defer wg.Done()
		c.readPump(ctx)
	}()

	wg.Wait()
}

func (c *Client) readPump(ctx context.Context) {
	defer c.Close()

	c.conn.SetReadLimit(maxMessageBytes)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			if gorilla.IsUnexpectedCloseError(err,
				gorilla.CloseGoingAway,
				gorilla.CloseNormalClosure,
				gorilla.CloseNoStatusReceived,
			) {
				c.log.Debug("ws: read error",
					zap.String("client_id", c.id),
					zap.Error(err),
				)
			}
			return
		}

		var msg proto.ClientMessage
		if err := proto.Decode(data, &msg); err != nil {
			c.log.Debug("ws: decode client message",
				zap.String("client_id", c.id),
				zap.Error(err),
			)
			c.sendError("DECODE_ERROR", "invalid message format")
			continue
		}

		c.hub.messageHandler.Handle(ctx, c, &msg)
	}
}

// writePump drains the send channel and sends periodic pings to detect dead connections.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case data, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel — tell the browser we're done.
				_ = c.conn.WriteMessage(gorilla.CloseMessage,
					gorilla.FormatCloseMessage(gorilla.CloseNormalClosure, ""))
				return
			}
			if err := c.conn.WriteMessage(gorilla.TextMessage, data); err != nil {
				c.log.Debug("ws: write error",
					zap.String("client_id", c.id),
					zap.Error(err),
				)
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(gorilla.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) sendError(code, message string) {
	msg := &proto.ServerMessage{
		Error: &proto.ErrorPayload{Code: code, Message: message},
	}
	data, err := proto.Encode(msg)
	if err != nil {
		return
	}
	c.Send(data)
}
