package notification

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 3 * time.Second

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(n *Notification) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	if n.ID == "" {
		n.ID = uuid.NewString()
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}

	const q = `
		INSERT INTO notifications (id, user_id, type, title, body, channel_id, message_id, workspace_id, is_read, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.db.Exec(ctx, q,
		n.ID, n.UserID, n.Type, n.Title, n.Body,
		n.ChannelID, n.MessageID, n.WorkspaceID, n.IsRead, n.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("notification repo: create: %w", err)
	}
	return nil
}

// ListForUser returns paginated notifications for a user, newest first.
func (r *PostgresRepository) ListForUser(userID string, limit, offset int) ([]*Notification, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `
		SELECT id, user_id, type, title, body, channel_id, message_id, workspace_id, is_read, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("notification repo: list for user: %w", err)
	}
	defer rows.Close()

	var ns []*Notification
	for rows.Next() {
		var n Notification
		if err := rows.Scan(
			&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body,
			&n.ChannelID, &n.MessageID, &n.WorkspaceID, &n.IsRead, &n.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("notification repo: scan: %w", err)
		}
		ns = append(ns, &n)
	}
	return ns, rows.Err()
}

// MarkRead flips is_read for a notification owned by the given user.
func (r *PostgresRepository) MarkRead(id, userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	const q = `UPDATE notifications SET is_read = true WHERE id = $1 AND user_id = $2`
	tag, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return fmt.Errorf("notification repo: mark read: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("notification not found")
	}
	return nil
}

