package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Message follows the Anthropic Messages API format.
type Message struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// MetadataSnapshot holds workspace metadata for the system prompt.
type MetadataSnapshot struct {
	Objects      []ObjectInfo `json:"objects"`
	UserLanguage string       `json:"userLanguage,omitempty"` // User's active UI language code
}

// ObjectInfo describes an object and its fields for the AI context.
type ObjectInfo struct {
	NameSingular string      `json:"nameSingular"`
	NamePlural   string      `json:"namePlural"`
	Label        string      `json:"label"`
	Module       string      `json:"module,omitempty"`
	IsSystem     bool        `json:"isSystem,omitempty"`
	IsCustom     bool        `json:"isCustom,omitempty"`
	Fields       []FieldInfo `json:"fields"`
	Relations    []RelInfo   `json:"relations,omitempty"`
}

// FieldInfo describes a field for the AI context.
type FieldInfo struct {
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Options  []string `json:"options,omitempty"`
	IsSystem bool     `json:"isSystem,omitempty"`
}

// RelInfo describes a relation for the AI context.
type RelInfo struct {
	FieldName    string `json:"fieldName"`
	TargetObject string `json:"targetObject"`
	Type         string `json:"type"`
}

// Session represents an active chat conversation.
type Session struct {
	ID               uuid.UUID        `json:"id"`
	WorkspaceID      uuid.UUID        `json:"workspaceId"`
	UserID           uuid.UUID        `json:"userId"`
	Messages         []Message        `json:"messages"`
	ToolCallCount    int              `json:"toolCallCount"`
	CreatedAt        time.Time        `json:"createdAt"`
	LastActivity     time.Time        `json:"lastActivity"`
	MetadataSnapshot MetadataSnapshot `json:"metadataSnapshot"`
	mu               sync.Mutex
}

// AddMessage appends a message and updates activity timestamp.
// Prunes oldest messages if over 100.
func (s *Session) AddMessage(msg Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Messages = append(s.Messages, msg)
	s.LastActivity = time.Now()
	if len(s.Messages) > 100 {
		// Keep system-relevant messages: remove oldest non-first messages
		s.Messages = append(s.Messages[:1], s.Messages[len(s.Messages)-99:]...)
	}
}

// IncrementToolCalls bumps the tool call counter.
func (s *Session) IncrementToolCalls() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ToolCallCount++
}

// SessionStore manages chat sessions with in-memory cache + DB persistence.
type SessionStore struct {
	sessions sync.Map
	ttl      time.Duration
	stopCh   chan struct{}
	convDB   *ConversationStore // nil = in-memory only (no persistence)
}

// NewSessionStore creates a store with background cleanup.
func NewSessionStore(ttl time.Duration) *SessionStore {
	ss := &SessionStore{
		ttl:    ttl,
		stopCh: make(chan struct{}),
	}
	go ss.cleanup()
	return ss
}

// SetConversationStore enables DB persistence for sessions.
func (ss *SessionStore) SetConversationStore(cs *ConversationStore) {
	ss.convDB = cs
}

// ConversationStore returns the DB store (for handler to use directly).
func (ss *SessionStore) ConversationStore() *ConversationStore {
	return ss.convDB
}

// Create initializes a new session and persists to DB.
func (ss *SessionStore) Create(ctx context.Context, workspaceID, userID uuid.UUID, title string) *Session {
	s := &Session{
		ID:           uuid.New(),
		WorkspaceID:  workspaceID,
		UserID:       userID,
		Messages:     make([]Message, 0),
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
	}
	ss.sessions.Store(s.ID, s)

	// Persist to DB
	if ss.convDB != nil {
		if err := ss.convDB.CreateConversation(ctx, s.ID, workspaceID, userID, title); err != nil {
			// Log but don't fail — in-memory still works
			fmt.Printf("ai: warning: failed to persist conversation: %v\n", err)
		}
	}

	return s
}

// Get retrieves a session by ID. Checks memory first, then DB on cache miss.
func (ss *SessionStore) Get(id uuid.UUID) *Session {
	v, ok := ss.sessions.Load(id)
	if ok {
		s := v.(*Session)
		if time.Since(s.LastActivity) > ss.ttl {
			ss.sessions.Delete(id)
			return nil
		}
		return s
	}
	return nil
}

// LoadFromDB loads a session from the database into the in-memory cache.
// Used on cache miss (e.g., after server restart).
func (ss *SessionStore) LoadFromDB(ctx context.Context, convID, wsID, userID uuid.UUID) *Session {
	if ss.convDB == nil {
		return nil
	}

	// Verify conversation belongs to this user+workspace
	conv, err := ss.convDB.GetConversation(ctx, convID, wsID, userID)
	if err != nil || conv == nil {
		return nil
	}

	// Load messages
	msgs, err := ss.convDB.LoadMessages(ctx, convID, 200)
	if err != nil {
		return nil
	}

	// Rebuild session from DB records
	s := &Session{
		ID:            conv.ID,
		WorkspaceID:   conv.WorkspaceID,
		UserID:        conv.UserID,
		Messages:      make([]Message, 0, len(msgs)),
		ToolCallCount: conv.ToolCallCount,
		CreatedAt:     conv.CreatedAt,
		LastActivity:  conv.UpdatedAt,
	}

	for _, m := range msgs {
		s.Messages = append(s.Messages, Message{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	// Cache it
	ss.sessions.Store(s.ID, s)
	return s
}

// PersistMessage saves a message to DB (called after each message exchange).
func (ss *SessionStore) PersistMessage(ctx context.Context, convID uuid.UUID, msg SaveMessageInput) {
	if ss.convDB == nil {
		return
	}
	if err := ss.convDB.SaveMessage(ctx, convID, msg); err != nil {
		fmt.Printf("ai: warning: failed to persist message: %v\n", err)
	}
}

// cleanup removes expired sessions every 5 minutes.
func (ss *SessionStore) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			ss.sessions.Range(func(key, value any) bool {
				s := value.(*Session)
				if time.Since(s.LastActivity) > ss.ttl {
					ss.sessions.Delete(key)
				}
				return true
			})
		case <-ss.stopCh:
			return
		}
	}
}

// Stop halts the background cleanup goroutine.
func (ss *SessionStore) Stop() {
	close(ss.stopCh)
}
