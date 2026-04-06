package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ConversationRecord represents a persisted conversation.
type ConversationRecord struct {
	ID             uuid.UUID `json:"id"`
	WorkspaceID    uuid.UUID `json:"workspaceId"`
	UserID         uuid.UUID `json:"userId"`
	Title          string    `json:"title"`
	MessageCount   int       `json:"messageCount"`
	ToolCallCount  int       `json:"toolCallCount"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// MessageRecord represents a persisted message.
type MessageRecord struct {
	ID             uuid.UUID        `json:"id"`
	ConversationID uuid.UUID        `json:"conversationId"`
	Seq            int              `json:"seq"`
	Role           string           `json:"role"`
	Content        json.RawMessage  `json:"content"`
	ToolName       *string          `json:"toolName,omitempty"`
	ToolInput      json.RawMessage  `json:"toolInput,omitempty"`
	ToolOutput     json.RawMessage  `json:"toolOutput,omitempty"`
	ToolSuccess    *bool            `json:"toolSuccess,omitempty"`
	ToolDurationMs *int             `json:"toolDurationMs,omitempty"`
	CreatedAt      time.Time        `json:"createdAt"`
}

// ConversationStore persists conversations to the database.
type ConversationStore struct {
	pool *pgxpool.Pool
}

// NewConversationStore creates a new DB-backed conversation store.
func NewConversationStore(pool *pgxpool.Pool) *ConversationStore {
	return &ConversationStore{pool: pool}
}

// CreateConversation inserts a new conversation record.
func (cs *ConversationStore) CreateConversation(ctx context.Context, id, wsID, userID uuid.UUID, title string) error {
	_, err := cs.pool.Exec(ctx, `
		INSERT INTO core.conversation (id, workspace_id, user_id, title)
		VALUES ($1, $2, $3, $4)
	`, id, wsID, userID, title)
	return err
}

// SaveMessage persists a single message and bumps the conversation counters.
func (cs *ConversationStore) SaveMessage(ctx context.Context, convID uuid.UUID, msg SaveMessageInput) error {
	_, err := cs.pool.Exec(ctx, `
		INSERT INTO core.conversation_message
			(conversation_id, seq, role, content, tool_name, tool_input, tool_output, tool_success, tool_duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, convID, msg.Seq, msg.Role, msg.Content, msg.ToolName, msg.ToolInput, msg.ToolOutput, msg.ToolSuccess, msg.ToolDurationMs)
	if err != nil {
		return fmt.Errorf("save message: %w", err)
	}

	// Update conversation counters
	toolInc := 0
	if msg.ToolName != nil {
		toolInc = 1
	}
	_, err = cs.pool.Exec(ctx, `
		UPDATE core.conversation
		SET message_count = message_count + 1,
		    tool_call_count = tool_call_count + $2,
		    updated_at = now()
		WHERE id = $1
	`, convID, toolInc)
	return err
}

// SaveMessageInput contains the data needed to persist a message.
type SaveMessageInput struct {
	Seq            int
	Role           string
	Content        json.RawMessage
	ToolName       *string
	ToolInput      json.RawMessage
	ToolOutput     json.RawMessage
	ToolSuccess    *bool
	ToolDurationMs *int
}

// ListConversations returns the user's recent conversations in a workspace.
func (cs *ConversationStore) ListConversations(ctx context.Context, wsID, userID uuid.UUID, limit int) ([]ConversationRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := cs.pool.Query(ctx, `
		SELECT id, workspace_id, user_id, title, message_count, tool_call_count,
		       status, created_at, updated_at
		FROM core.conversation
		WHERE workspace_id = $1 AND user_id = $2
		ORDER BY updated_at DESC
		LIMIT $3
	`, wsID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []ConversationRecord
	for rows.Next() {
		var c ConversationRecord
		if err := rows.Scan(&c.ID, &c.WorkspaceID, &c.UserID, &c.Title,
			&c.MessageCount, &c.ToolCallCount, &c.Status,
			&c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

// LoadMessages loads all messages for a conversation (ordered by seq).
func (cs *ConversationStore) LoadMessages(ctx context.Context, convID uuid.UUID, limit int) ([]MessageRecord, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := cs.pool.Query(ctx, `
		SELECT id, conversation_id, seq, role, content,
		       tool_name, tool_input, tool_output, tool_success, tool_duration_ms,
		       created_at
		FROM core.conversation_message
		WHERE conversation_id = $1
		ORDER BY seq
		LIMIT $2
	`, convID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []MessageRecord
	for rows.Next() {
		var m MessageRecord
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Seq, &m.Role, &m.Content,
			&m.ToolName, &m.ToolInput, &m.ToolOutput, &m.ToolSuccess, &m.ToolDurationMs,
			&m.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

// GetConversation loads a single conversation by ID (scoped to user+workspace).
func (cs *ConversationStore) GetConversation(ctx context.Context, convID, wsID, userID uuid.UUID) (*ConversationRecord, error) {
	var c ConversationRecord
	err := cs.pool.QueryRow(ctx, `
		SELECT id, workspace_id, user_id, title, message_count, tool_call_count,
		       status, created_at, updated_at
		FROM core.conversation
		WHERE id = $1 AND workspace_id = $2 AND user_id = $3
	`, convID, wsID, userID).Scan(&c.ID, &c.WorkspaceID, &c.UserID, &c.Title,
		&c.MessageCount, &c.ToolCallCount, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// DeleteConversation deletes a conversation and its messages.
func (cs *ConversationStore) DeleteConversation(ctx context.Context, convID, wsID, userID uuid.UUID) error {
	_, err := cs.pool.Exec(ctx, `
		DELETE FROM core.conversation_message WHERE conversation_id = $1
	`, convID)
	if err != nil {
		return fmt.Errorf("delete messages: %w", err)
	}
	tag, err := cs.pool.Exec(ctx, `
		DELETE FROM core.conversation
		WHERE id = $1 AND workspace_id = $2 AND user_id = $3
	`, convID, wsID, userID)
	if err != nil {
		return fmt.Errorf("delete conversation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("conversation not found")
	}
	return nil
}

// RenameConversation updates the title of a conversation.
func (cs *ConversationStore) RenameConversation(ctx context.Context, convID, wsID, userID uuid.UUID, title string) error {
	tag, err := cs.pool.Exec(ctx, `
		UPDATE core.conversation SET title = $4, updated_at = now()
		WHERE id = $1 AND workspace_id = $2 AND user_id = $3
	`, convID, wsID, userID, title)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("conversation not found")
	}
	return nil
}

// GetMostRecentConversation returns the user's most recent active conversation
// within the given time window.
func (cs *ConversationStore) GetMostRecentConversation(ctx context.Context, wsID, userID uuid.UUID, within time.Duration) (*ConversationRecord, error) {
	var c ConversationRecord
	err := cs.pool.QueryRow(ctx, `
		SELECT id, workspace_id, user_id, title, message_count, tool_call_count,
		       status, created_at, updated_at
		FROM core.conversation
		WHERE workspace_id = $1 AND user_id = $2
		  AND status = 'active'
		  AND updated_at > now() - $3::interval
		ORDER BY updated_at DESC
		LIMIT 1
	`, wsID, userID, fmt.Sprintf("%d seconds", int(within.Seconds()))).Scan(
		&c.ID, &c.WorkspaceID, &c.UserID, &c.Title,
		&c.MessageCount, &c.ToolCallCount, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}
