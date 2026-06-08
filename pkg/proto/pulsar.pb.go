// Package proto defines all WebSocket message types for the pulsar platform.
//
// The canonical schema lives in pulsar.proto; run "make proto" to regenerate
// binary-protobuf Go stubs from it. This file provides equivalent Go structs
// that use JSON as the wire format so the project compiles without protoc.
// Swapping to binary protobuf is a one-line change in Encode/Decode.
package proto

import "encoding/json"

// PresenceStatus mirrors the proto enum.
type PresenceStatus int32

const (
	PresenceStatusUnspecified PresenceStatus = 0
	PresenceStatusOnline      PresenceStatus = 1
	PresenceStatusOffline     PresenceStatus = 2
	PresenceStatusAway        PresenceStatus = 3
)

// ─── Wire helpers ────────────────────────────────────────────────────────────

func Encode(v any) ([]byte, error) { return json.Marshal(v) }
func Decode(data []byte, v any) error { return json.Unmarshal(data, v) }

// ─── Client → Server ────────────────────────────────────────────────────────

type ClientMessage struct {
	TraceID        string          `json:"trace_id,omitempty"`
	SendMessage    *SendMessage    `json:"send_message,omitempty"`
	EditMessage    *EditMessage    `json:"edit_message,omitempty"`
	DeleteMessage  *DeleteMessage  `json:"delete_message,omitempty"`
	AddReaction    *AddReaction    `json:"add_reaction,omitempty"`
	RemoveReaction *RemoveReaction `json:"remove_reaction,omitempty"`
	TypingStart    *TypingStart    `json:"typing_start,omitempty"`
	TypingStop     *TypingStop     `json:"typing_stop,omitempty"`
	MarkRead       *MarkRead       `json:"mark_read,omitempty"`
	JoinChannel    *JoinChannel    `json:"join_channel,omitempty"`
	LeaveChannel   *LeaveChannel   `json:"leave_channel,omitempty"`
}

type SendMessage struct {
	ChannelID      string   `json:"channel_id"`
	Content        string   `json:"content"`
	ThreadParentID string   `json:"thread_parent_id,omitempty"`
	AttachmentIDs  []string `json:"attachment_ids,omitempty"`
}

type EditMessage struct {
	MessageID string `json:"message_id"`
	Content   string `json:"content"`
}

type DeleteMessage struct {
	MessageID string `json:"message_id"`
}

type AddReaction struct {
	MessageID string `json:"message_id"`
	Emoji     string `json:"emoji"`
}

type RemoveReaction struct {
	MessageID string `json:"message_id"`
	Emoji     string `json:"emoji"`
}

type TypingStart struct {
	ChannelID string `json:"channel_id"`
}

type TypingStop struct {
	ChannelID string `json:"channel_id"`
}

type MarkRead struct {
	ChannelID string `json:"channel_id"`
	MessageID string `json:"message_id"`
}

type JoinChannel struct {
	ChannelID string `json:"channel_id"`
}

type LeaveChannel struct {
	ChannelID string `json:"channel_id"`
}

// ─── Server → Client ────────────────────────────────────────────────────────

type ServerMessage struct {
	TraceID         string           `json:"trace_id,omitempty"`
	MessageCreated  *MessagePayload  `json:"message_created,omitempty"`
	MessageEdited   *MessagePayload  `json:"message_edited,omitempty"`
	MessageDeleted  *DeletedMessage  `json:"message_deleted,omitempty"`
	ReactionAdded   *ReactionEvent   `json:"reaction_added,omitempty"`
	ReactionRemoved *ReactionEvent   `json:"reaction_removed,omitempty"`
	TypingIndicator *TypingIndicator `json:"typing_indicator,omitempty"`
	PresenceUpdate  *PresenceUpdate  `json:"presence_update,omitempty"`
	ChannelJoined   *ChannelJoined   `json:"channel_joined,omitempty"`
	Error           *ErrorPayload    `json:"error,omitempty"`
	Ack             *AckPayload      `json:"ack,omitempty"`
}

type MessagePayload struct {
	ID             string        `json:"id"`
	ChannelID      string        `json:"channel_id"`
	UserID         string        `json:"user_id"`
	Content        string        `json:"content"`
	Attachments    []*Attachment `json:"attachments,omitempty"`
	Reactions      []*Reaction   `json:"reactions,omitempty"`
	ThreadParentID string        `json:"thread_parent_id,omitempty"`
	EditedAt       string        `json:"edited_at,omitempty"`
	CreatedAt      int64         `json:"created_at"`
}

type DeletedMessage struct {
	MessageID string `json:"message_id"`
	ChannelID string `json:"channel_id"`
	DeletedBy string `json:"deleted_by"`
}

type ReactionEvent struct {
	MessageID string `json:"message_id"`
	ChannelID string `json:"channel_id"`
	UserID    string `json:"user_id"`
	Emoji     string `json:"emoji"`
}

type TypingIndicator struct {
	UserID    string `json:"user_id"`
	ChannelID string `json:"channel_id"`
	IsTyping  bool   `json:"is_typing"`
}

type PresenceUpdate struct {
	UserID      string         `json:"user_id"`
	WorkspaceID string         `json:"workspace_id"`
	Status      PresenceStatus `json:"status"`
}

type ChannelJoined struct {
	ChannelID   string `json:"channel_id"`
	ChannelName string `json:"channel_name"`
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type AckPayload struct {
	MessageID string `json:"message_id"`
	Timestamp int64  `json:"timestamp"`
}

type Attachment struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	URL         string `json:"url"`
}

type Reaction struct {
	Emoji   string   `json:"emoji"`
	Count   int32    `json:"count"`
	UserIDs []string `json:"user_ids,omitempty"`
}
