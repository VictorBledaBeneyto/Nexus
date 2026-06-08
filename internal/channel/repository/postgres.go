// Package repository provides the PostgreSQL implementation of channel.Repository.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vicbl/pulsar/internal/channel"
)

const dbTimeout = 3 * time.Second

// Postgres implements channel.Repository.
type Postgres struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (r *Postgres) Create(ch *channel.Channel) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		INSERT INTO channels (id, workspace_id, name, slug, type, topic, description, created_by, is_archived, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.db.Exec(ctx, q,
		ch.ID, ch.WorkspaceID, ch.Name, ch.Slug, ch.Type,
		ch.Topic, ch.Description, ch.CreatedBy, ch.IsArchived, ch.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("channel repo: create: %w", err)
	}
	return nil
}

func (r *Postgres) FindByID(id string) (*channel.Channel, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT id, workspace_id, name, slug, type, topic, description,
		       created_by, last_message_id, last_activity_at, is_archived, created_at
		FROM channels WHERE id = $1`

	row := r.db.QueryRow(ctx, q, id)
	return scanChannel(row)
}

// ListForWorkspace returns channels visible to the given user in a workspace.
// Public channels are always included; private channels only if the user is a member.
func (r *Postgres) ListForWorkspace(workspaceID, userID string) ([]*channel.Channel, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT c.id, c.workspace_id, c.name, c.slug, c.type, c.topic, c.description,
		       c.created_by, c.last_message_id, c.last_activity_at, c.is_archived, c.created_at
		FROM channels c
		WHERE c.workspace_id = $1
		  AND c.is_archived = false
		  AND (
		    c.type = 'public'
		    OR EXISTS (
		      SELECT 1 FROM channel_members cm
		      WHERE cm.channel_id = c.id AND cm.user_id = $2
		    )
		  )
		ORDER BY c.last_activity_at DESC NULLS LAST`

	rows, err := r.db.Query(ctx, q, workspaceID, userID)
	if err != nil {
		return nil, fmt.Errorf("channel repo: list for workspace: %w", err)
	}
	defer rows.Close()

	var channels []*channel.Channel
	for rows.Next() {
		ch, err := scanChannel(rows)
		if err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func (r *Postgres) AddMember(m *channel.Member) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		INSERT INTO channel_members (channel_id, user_id, notification_pref, joined_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (channel_id, user_id) DO NOTHING`

	tag, err := r.db.Exec(ctx, q, m.ChannelID, m.UserID, m.NotificationPref, m.JoinedAt)
	if err != nil {
		return fmt.Errorf("channel repo: add member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return channel.ErrAlreadyMember
	}
	return nil
}

func (r *Postgres) RemoveMember(channelID, userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `DELETE FROM channel_members WHERE channel_id = $1 AND user_id = $2`
	_, err := r.db.Exec(ctx, q, channelID, userID)
	if err != nil {
		return fmt.Errorf("channel repo: remove member: %w", err)
	}
	return nil
}

func (r *Postgres) GetMember(channelID, userID string) (*channel.Member, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT channel_id, user_id, last_read_message_id, notification_pref, joined_at
		FROM channel_members WHERE channel_id = $1 AND user_id = $2`

	row := r.db.QueryRow(ctx, q, channelID, userID)
	return scanMember(row)
}

func (r *Postgres) IsMember(channelID, userID string) (bool, error) {
	_, err := r.GetMember(channelID, userID)
	if err != nil {
		if errors.Is(err, channel.ErrNotMember) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *Postgres) ListMembersForUser(userID string) ([]*channel.Member, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT channel_id, user_id, last_read_message_id, notification_pref, joined_at
		FROM channel_members WHERE user_id = $1`

	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("channel repo: list members for user: %w", err)
	}
	defer rows.Close()

	var members []*channel.Member
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

// UpdateLastMessage updates the denormalised last_message_id and last_activity_at columns.
func (r *Postgres) UpdateLastMessage(channelID, messageID string, at time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `UPDATE channels SET last_message_id = $1, last_activity_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, q, messageID, at, channelID)
	if err != nil {
		return fmt.Errorf("channel repo: update last message: %w", err)
	}
	return nil
}

func (r *Postgres) UpdateLastRead(channelID, userID, messageID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		UPDATE channel_members SET last_read_message_id = $1
		WHERE channel_id = $2 AND user_id = $3`

	_, err := r.db.Exec(ctx, q, messageID, channelID, userID)
	if err != nil {
		return fmt.Errorf("channel repo: update last read: %w", err)
	}
	return nil
}

func scanChannel(row pgx.Row) (*channel.Channel, error) {
	var ch channel.Channel
	err := row.Scan(
		&ch.ID, &ch.WorkspaceID, &ch.Name, &ch.Slug, &ch.Type,
		&ch.Topic, &ch.Description, &ch.CreatedBy,
		&ch.LastMessageID, &ch.LastActivityAt, &ch.IsArchived, &ch.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, channel.ErrNotFound
		}
		return nil, fmt.Errorf("channel repo: scan: %w", err)
	}
	return &ch, nil
}

func scanMember(row pgx.Row) (*channel.Member, error) {
	var m channel.Member
	err := row.Scan(&m.ChannelID, &m.UserID, &m.LastReadMessageID, &m.NotificationPref, &m.JoinedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, channel.ErrNotMember
		}
		return nil, fmt.Errorf("channel repo: scan member: %w", err)
	}
	return &m, nil
}
