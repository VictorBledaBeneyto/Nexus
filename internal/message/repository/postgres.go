// Package repository provides the PostgreSQL implementation of message.Repository.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vicbl/pulsar/internal/message"
)

const dbTimeout = 3 * time.Second

type Postgres struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (r *Postgres) Create(msg *message.Message) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		INSERT INTO messages (id, channel_id, user_id, content, thread_parent_id,
		                      is_edited, is_deleted, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(ctx, q,
		msg.ID, msg.ChannelID, msg.UserID, msg.Content, msg.ThreadParentID,
		msg.IsEdited, msg.IsDeleted, msg.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("message repo: create: %w", err)
	}
	return nil
}

func (r *Postgres) FindByID(id string) (*message.Message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT id, channel_id, user_id, content, thread_parent_id,
		       is_edited, edited_at, is_deleted, created_at
		FROM messages WHERE id = $1`

	row := r.db.QueryRow(ctx, q, id)
	return scanMessage(row)
}

func (r *Postgres) Update(msg *message.Message) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		UPDATE messages
		SET content = $1, is_edited = $2, edited_at = $3, is_deleted = $4
		WHERE id = $5`

	_, err := r.db.Exec(ctx, q, msg.Content, msg.IsEdited, msg.EditedAt, msg.IsDeleted, msg.ID)
	if err != nil {
		return fmt.Errorf("message repo: update: %w", err)
	}
	return nil
}

// ListByChannel uses keyset pagination on (created_at, id) — O(1) regardless of table size.
// limit is capped at 100 by the service layer.
func (r *Postgres) ListByChannel(channelID string, cursor *message.Cursor, limit int) ([]*message.Message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	var rows pgx.Rows
	var err error

	if cursor == nil {
		const q = `
			SELECT id, channel_id, user_id, content, thread_parent_id,
			       is_edited, edited_at, is_deleted, created_at
			FROM messages
			WHERE channel_id = $1 AND thread_parent_id IS NULL AND is_deleted = false
			ORDER BY created_at DESC
			LIMIT $2`
		rows, err = r.db.Query(ctx, q, channelID, limit)
	} else {
		const q = `
			SELECT id, channel_id, user_id, content, thread_parent_id,
			       is_edited, edited_at, is_deleted, created_at
			FROM messages
			WHERE channel_id = $1
			  AND thread_parent_id IS NULL
			  AND is_deleted = false
			  AND (created_at, id) < ($2, $3)
			ORDER BY created_at DESC
			LIMIT $4`
		rows, err = r.db.Query(ctx, q, channelID, cursor.LastCreatedAt, cursor.LastID, limit)
	}

	if err != nil {
		return nil, fmt.Errorf("message repo: list by channel: %w", err)
	}
	defer rows.Close()
	return collectMessages(rows)
}

func (r *Postgres) ListThreadReplies(parentID string, cursor *message.Cursor, limit int) ([]*message.Message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	var rows pgx.Rows
	var err error

	if cursor == nil {
		const q = `
			SELECT id, channel_id, user_id, content, thread_parent_id,
			       is_edited, edited_at, is_deleted, created_at
			FROM messages
			WHERE thread_parent_id = $1 AND is_deleted = false
			ORDER BY created_at ASC
			LIMIT $2`
		rows, err = r.db.Query(ctx, q, parentID, limit)
	} else {
		const q = `
			SELECT id, channel_id, user_id, content, thread_parent_id,
			       is_edited, edited_at, is_deleted, created_at
			FROM messages
			WHERE thread_parent_id = $1
			  AND is_deleted = false
			  AND (created_at, id) > ($2, $3)
			ORDER BY created_at ASC
			LIMIT $4`
		rows, err = r.db.Query(ctx, q, parentID, cursor.LastCreatedAt, cursor.LastID, limit)
	}

	if err != nil {
		return nil, fmt.Errorf("message repo: list thread replies: %w", err)
	}
	defer rows.Close()
	return collectMessages(rows)
}

func (r *Postgres) Search(workspaceID, query, channelID, fromUserID string, before time.Time, limit int) ([]*message.Message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	// NULLIF converts empty string to NULL so optional uuid filters skip cleanly;
	// direct comparison of '' against a uuid column causes a Postgres type error.
	const q = `
		SELECT m.id, m.channel_id, m.user_id, m.content, m.thread_parent_id,
		       m.is_edited, m.edited_at, m.is_deleted, m.created_at
		FROM messages m
		JOIN channels c ON c.id = m.channel_id
		WHERE c.workspace_id = $1
		  AND m.is_deleted = false
		  AND m.search_vector @@ plainto_tsquery('simple', $2)
		  AND (NULLIF($3, '') IS NULL OR m.channel_id = NULLIF($3, '')::uuid)
		  AND (NULLIF($4, '') IS NULL OR m.user_id    = NULLIF($4, '')::uuid)
		  AND ($5::timestamptz IS NULL OR m.created_at < $5)
		ORDER BY ts_rank(m.search_vector, plainto_tsquery('simple', $2)) DESC
		LIMIT $6`

	var beforePtr *time.Time
	if !before.IsZero() {
		beforePtr = &before
	}

	rows, err := r.db.Query(ctx, q, workspaceID, query, channelID, fromUserID, beforePtr, limit)
	if err != nil {
		return nil, fmt.Errorf("message repo: search: %w", err)
	}
	defer rows.Close()
	return collectMessages(rows)
}

func (r *Postgres) AddReaction(rx *message.Reaction) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		INSERT INTO reactions (message_id, user_id, emoji)
		VALUES ($1, $2, $3)
		ON CONFLICT (message_id, user_id, emoji) DO NOTHING`

	tag, err := r.db.Exec(ctx, q, rx.MessageID, rx.UserID, rx.Emoji)
	if err != nil {
		return fmt.Errorf("message repo: add reaction: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return message.ErrReactionExists
	}
	return nil
}

func (r *Postgres) RemoveReaction(messageID, userID, emoji string) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `DELETE FROM reactions WHERE message_id = $1 AND user_id = $2 AND emoji = $3`
	tag, err := r.db.Exec(ctx, q, messageID, userID, emoji)
	if err != nil {
		return fmt.Errorf("message repo: remove reaction: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return message.ErrReactionNotFound
	}
	return nil
}

func (r *Postgres) ListReactions(messageID string) ([]*message.Reaction, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `SELECT message_id, user_id, emoji FROM reactions WHERE message_id = $1`
	rows, err := r.db.Query(ctx, q, messageID)
	if err != nil {
		return nil, fmt.Errorf("message repo: list reactions: %w", err)
	}
	defer rows.Close()

	var reactions []*message.Reaction
	for rows.Next() {
		var rx message.Reaction
		if err := rows.Scan(&rx.MessageID, &rx.UserID, &rx.Emoji); err != nil {
			return nil, fmt.Errorf("message repo: scan reaction: %w", err)
		}
		reactions = append(reactions, &rx)
	}
	return reactions, rows.Err()
}

func (r *Postgres) AddAttachment(a *message.Attachment) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		INSERT INTO attachments (id, message_id, filename, content_type, size_bytes, storage_key, url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(ctx, q,
		a.ID, a.MessageID, a.Filename, a.ContentType, a.SizeBytes, a.StorageKey, a.URL, a.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("message repo: add attachment: %w", err)
	}
	return nil
}

func (r *Postgres) ListAttachments(messageID string) ([]*message.Attachment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT id, message_id, filename, content_type, size_bytes, storage_key, url, created_at
		FROM attachments WHERE message_id = $1`

	rows, err := r.db.Query(ctx, q, messageID)
	if err != nil {
		return nil, fmt.Errorf("message repo: list attachments: %w", err)
	}
	defer rows.Close()

	var attachments []*message.Attachment
	for rows.Next() {
		var a message.Attachment
		if err := rows.Scan(&a.ID, &a.MessageID, &a.Filename, &a.ContentType,
			&a.SizeBytes, &a.StorageKey, &a.URL, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("message repo: scan attachment: %w", err)
		}
		attachments = append(attachments, &a)
	}
	return attachments, rows.Err()
}

func scanMessage(row pgx.Row) (*message.Message, error) {
	var m message.Message
	err := row.Scan(
		&m.ID, &m.ChannelID, &m.UserID, &m.Content, &m.ThreadParentID,
		&m.IsEdited, &m.EditedAt, &m.IsDeleted, &m.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, message.ErrNotFound
		}
		return nil, fmt.Errorf("message repo: scan: %w", err)
	}
	return &m, nil
}

func collectMessages(rows pgx.Rows) ([]*message.Message, error) {
	var msgs []*message.Message
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}
