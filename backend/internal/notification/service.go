package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Notification represents an in-app notification.
type Notification struct {
	ID          uuid.UUID  `json:"id"`
	WorkspaceID uuid.UUID  `json:"workspaceId"`
	RecipientID uuid.UUID  `json:"recipientId"`
	Type        string     `json:"type"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	Link        string     `json:"link"`
	IsRead      bool       `json:"isRead"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// Service handles notification CRUD.
type Service struct {
	pool *pgxpool.Pool
}

// NewService creates a new notification service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Create inserts a notification.
func (s *Service) Create(ctx context.Context, workspaceID, recipientID uuid.UUID, notifType, title, body, link string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.notification (id, workspace_id, recipient_id, type, title, body, link, is_read, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, false, now())
	`, uuid.New(), workspaceID, recipientID, notifType, title, body, link)
	if err != nil {
		return fmt.Errorf("create notification: %w", err)
	}
	return nil
}

// ListForUser returns recent notifications for a user.
func (s *Service) ListForUser(ctx context.Context, workspaceID, userID uuid.UUID, limit int) ([]Notification, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, workspace_id, recipient_id, type, title, body, link, is_read, created_at
		FROM metadata.notification
		WHERE workspace_id = $1 AND recipient_id = $2
		ORDER BY created_at DESC
		LIMIT $3
	`, workspaceID, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	var notifs []Notification
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.WorkspaceID, &n.RecipientID, &n.Type, &n.Title, &n.Body, &n.Link, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		notifs = append(notifs, n)
	}
	return notifs, nil
}

// CountUnread returns unread notification count.
func (s *Service) CountUnread(ctx context.Context, workspaceID, userID uuid.UUID) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM metadata.notification
		WHERE workspace_id = $1 AND recipient_id = $2 AND is_read = false
	`, workspaceID, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count unread: %w", err)
	}
	return count, nil
}

// MarkRead marks a single notification as read.
func (s *Service) MarkRead(ctx context.Context, id, userID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE metadata.notification SET is_read = true
		WHERE id = $1 AND recipient_id = $2
	`, id, userID)
	if err != nil {
		return fmt.Errorf("mark read: %w", err)
	}
	return nil
}

// MarkAllRead marks all notifications as read for a user.
func (s *Service) MarkAllRead(ctx context.Context, workspaceID, userID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE metadata.notification SET is_read = true
		WHERE workspace_id = $1 AND recipient_id = $2 AND is_read = false
	`, workspaceID, userID)
	if err != nil {
		return fmt.Errorf("mark all read: %w", err)
	}
	return nil
}
