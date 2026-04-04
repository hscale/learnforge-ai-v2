package ai

import (
	"encoding/json"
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

// SessionStore manages chat sessions in memory with TTL cleanup.
type SessionStore struct {
	sessions sync.Map
	ttl      time.Duration
	stopCh   chan struct{}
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

// Create initializes a new session.
func (ss *SessionStore) Create(workspaceID, userID uuid.UUID) *Session {
	s := &Session{
		ID:           uuid.New(),
		WorkspaceID:  workspaceID,
		UserID:       userID,
		Messages:     make([]Message, 0),
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
	}
	ss.sessions.Store(s.ID, s)
	return s
}

// Get retrieves a session by ID, returns nil if expired or missing.
func (ss *SessionStore) Get(id uuid.UUID) *Session {
	v, ok := ss.sessions.Load(id)
	if !ok {
		return nil
	}
	s := v.(*Session)
	if time.Since(s.LastActivity) > ss.ttl {
		ss.sessions.Delete(id)
		return nil
	}
	return s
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
