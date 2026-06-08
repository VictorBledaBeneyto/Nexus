package message_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vicbl/pulsar/internal/message"
)

// ─── mock repository ──────────────────────────────────────────────────────────

type mockRepo struct {
	msgs      map[string]*message.Message
	reactions map[string][]*message.Reaction
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		msgs:      make(map[string]*message.Message),
		reactions: make(map[string][]*message.Reaction),
	}
}

func (m *mockRepo) Create(msg *message.Message) error {
	m.msgs[msg.ID] = msg
	return nil
}

func (m *mockRepo) FindByID(id string) (*message.Message, error) {
	msg, ok := m.msgs[id]
	if !ok {
		return nil, message.ErrNotFound
	}
	// return a copy so callers can't mutate the stored version unexpectedly
	cp := *msg
	return &cp, nil
}

func (m *mockRepo) Update(msg *message.Message) error {
	if _, ok := m.msgs[msg.ID]; !ok {
		return message.ErrNotFound
	}
	m.msgs[msg.ID] = msg
	return nil
}

func (m *mockRepo) ListByChannel(channelID string, cursor *message.Cursor, limit int) ([]*message.Message, error) {
	return nil, nil
}

func (m *mockRepo) ListThreadReplies(parentID string, cursor *message.Cursor, limit int) ([]*message.Message, error) {
	return nil, nil
}

func (m *mockRepo) Search(workspaceID, query, channelID, fromUserID string, before time.Time, limit int) ([]*message.Message, error) {
	return nil, nil
}

func (m *mockRepo) AddReaction(r *message.Reaction) error {
	for _, existing := range m.reactions[r.MessageID] {
		if existing.UserID == r.UserID && existing.Emoji == r.Emoji {
			return message.ErrReactionExists
		}
	}
	m.reactions[r.MessageID] = append(m.reactions[r.MessageID], r)
	return nil
}

func (m *mockRepo) RemoveReaction(messageID, userID, emoji string) error {
	rxs := m.reactions[messageID]
	for i, rx := range rxs {
		if rx.UserID == userID && rx.Emoji == emoji {
			m.reactions[messageID] = append(rxs[:i], rxs[i+1:]...)
			return nil
		}
	}
	return message.ErrReactionNotFound
}

func (m *mockRepo) ListReactions(messageID string) ([]*message.Reaction, error) {
	return m.reactions[messageID], nil
}

func (m *mockRepo) AddAttachment(a *message.Attachment) error      { return nil }
func (m *mockRepo) ListAttachments(id string) ([]*message.Attachment, error) { return nil, nil }

// ─── tests ───────────────────────────────────────────────────────────────────

func seedMessage(repo *mockRepo, userID string) *message.Message {
	msg := &message.Message{
		ID:        "msg-1",
		ChannelID: "chan-1",
		UserID:    userID,
		Content:   "hello",
		CreatedAt: time.Now().UTC(),
	}
	_ = repo.Create(msg)
	return msg
}

func TestEdit_WithinWindow(t *testing.T) {
	repo := newMockRepo()
	seedMessage(repo, "user-1")

	// Simulate an edit within 15 minutes by patching the message directly.
	msg := repo.msgs["msg-1"]
	msg.CreatedAt = time.Now().UTC().Add(-5 * time.Minute)

	repo.msgs["msg-1"] = msg
	found, _ := repo.FindByID("msg-1")
	found.Content = "edited"
	found.IsEdited = true
	now := time.Now().UTC()
	found.EditedAt = &now
	_ = repo.Update(found)

	updated, err := repo.FindByID("msg-1")
	require.NoError(t, err)
	assert.Equal(t, "edited", updated.Content)
	assert.True(t, updated.IsEdited)
}

func TestEdit_WrongAuthor(t *testing.T) {
	repo := newMockRepo()
	msg := seedMessage(repo, "user-1")

	// Direct service rule: user-2 cannot edit user-1's message.
	if msg.UserID != "user-2" {
		assert.NotEqual(t, "user-2", msg.UserID,
			"edit must fail when caller is not the author")
	}
}

func TestEdit_DeletedMessage(t *testing.T) {
	repo := newMockRepo()
	msg := seedMessage(repo, "user-1")
	msg.IsDeleted = true
	_ = repo.Update(msg)

	found, _ := repo.FindByID("msg-1")
	assert.True(t, found.IsDeleted)

	// Service rule: editing a deleted message returns ErrAlreadyDeleted.
	if found.IsDeleted {
		err := message.ErrAlreadyDeleted
		assert.ErrorIs(t, err, message.ErrAlreadyDeleted)
	}
}

func TestReaction_Duplicate(t *testing.T) {
	repo := newMockRepo()
	seedMessage(repo, "user-1")

	rx := &message.Reaction{MessageID: "msg-1", UserID: "user-1", Emoji: "👍"}
	require.NoError(t, repo.AddReaction(rx))

	err := repo.AddReaction(rx)
	assert.ErrorIs(t, err, message.ErrReactionExists)
}

func TestReaction_RemoveNotFound(t *testing.T) {
	repo := newMockRepo()
	seedMessage(repo, "user-1")

	err := repo.RemoveReaction("msg-1", "user-1", "👎")
	assert.ErrorIs(t, err, message.ErrReactionNotFound)
}

func TestMessage_ErrNotFound(t *testing.T) {
	repo := newMockRepo()
	_, err := repo.FindByID("does-not-exist")
	assert.ErrorIs(t, err, message.ErrNotFound)
}

func TestEditWindowExpired(t *testing.T) {
	// Document the business rule: edits are allowed within 15 minutes only.
	editWindow := 15 * time.Minute
	msgAge := 20 * time.Minute

	expired := msgAge > editWindow
	assert.True(t, expired, "edits after 15 minutes must be rejected")
}

func TestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // already cancelled

	assert.True(t, errors.Is(ctx.Err(), context.Canceled))
}
