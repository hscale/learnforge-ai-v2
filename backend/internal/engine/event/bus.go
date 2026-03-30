package event

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Handler is a function that handles an event.
type Handler func(ctx context.Context, evt Event)

// SyncHook is a function that runs before async handlers.
// Returns an error to veto the event (prevent async dispatch).
type SyncHook func(ctx context.Context, evt Event) error

// Bus provides sync hooks and async event dispatch.
type Bus struct {
	mu          sync.RWMutex
	syncHooks   map[EventType][]SyncHook
	subscribers map[EventType][]Handler
	pool        *pgxpool.Pool // optional, for pg_notify
}

// NewBus creates a new event bus.
func NewBus() *Bus {
	return &Bus{
		syncHooks:   make(map[EventType][]SyncHook),
		subscribers: make(map[EventType][]Handler),
	}
}

// SetPool sets the database pool for pg_notify support.
func (b *Bus) SetPool(pool *pgxpool.Pool) {
	b.pool = pool
}

// RegisterSyncHook registers a synchronous hook that runs before async handlers.
// If a sync hook returns an error, the event is vetoed and async handlers don't run.
func (b *Bus) RegisterSyncHook(eventType EventType, hook SyncHook) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.syncHooks[eventType] = append(b.syncHooks[eventType], hook)
}

// Subscribe registers an async handler for an event type.
func (b *Bus) Subscribe(eventType EventType, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[eventType] = append(b.subscribers[eventType], handler)
}

// Publish dispatches an event: runs sync hooks first, then async subscribers.
// If any sync hook returns an error, the event is vetoed.
func (b *Bus) Publish(ctx context.Context, evt Event) error {
	b.mu.RLock()
	hooks := b.syncHooks[evt.Type]
	handlers := b.subscribers[evt.Type]
	b.mu.RUnlock()

	// Phase 1: sync hooks (can veto)
	for _, hook := range hooks {
		if err := hook(ctx, evt); err != nil {
			return fmt.Errorf("event %s vetoed: %w", evt.Type, err)
		}
	}

	// Phase 2: async subscribers
	for _, h := range handlers {
		go func(handler Handler) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("event handler panic for %s: %v", evt.Type, r)
				}
			}()
			handler(ctx, evt)
		}(h)
	}

	// Phase 3: pg_notify (if pool is set)
	if b.pool != nil {
		go b.pgNotify(ctx, evt)
	}

	return nil
}

// pgNotify sends a PostgreSQL NOTIFY for realtime/SSE delivery.
func (b *Bus) pgNotify(ctx context.Context, evt Event) {
	payload, err := json.Marshal(map[string]interface{}{
		"type":        string(evt.Type),
		"workspaceId": evt.WorkspaceID.String(),
		"objectName":  evt.ObjectName,
		"recordId":    evt.RecordID.String(),
	})
	if err != nil {
		return
	}

	_, err = b.pool.Exec(ctx, "SELECT pg_notify('bpms_events', $1)", string(payload))
	if err != nil {
		log.Printf("pg_notify failed: %v", err)
	}
}
