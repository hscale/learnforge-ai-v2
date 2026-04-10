package mail

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ResolveThread walks the References + In-Reply-To chain and returns the
// thread id that an incoming message belongs to. If no parent is found, a
// new email_thread row is created and its id returned.
//
// `schema` is the workspace schema name. `parentIDs` is the candidate list,
// caller-preferred order first. `newThread` signals whether a new thread was
// created so the caller can emit an email.threadStarted event.
func ResolveThread(
	ctx context.Context,
	pool *pgxpool.Pool,
	schema string,
	parentIDs []string,
	subject string,
	fromAddress string,
) (threadID uuid.UUID, newThread bool, err error) {
	// Single round-trip to look up any prior message that carries one of the
	// parent Message-IDs. Caller-preferred ordering is preserved by walking
	// parentIDs and picking the first hit.
	if len(parentIDs) > 0 {
		hits := map[string]uuid.UUID{}
		q := fmt.Sprintf(
			`SELECT message_id, thread_id FROM %q.email_message WHERE message_id = ANY($1)`,
			schema,
		)
		rows, qerr := pool.Query(ctx, q, parentIDs)
		if qerr == nil {
			defer rows.Close()
			for rows.Next() {
				var mid string
				var tid uuid.UUID
				if scanErr := rows.Scan(&mid, &tid); scanErr == nil {
					hits[mid] = tid
				}
			}
			for _, pid := range parentIDs {
				if tid, ok := hits[pid]; ok {
					return tid, false, nil
				}
			}
		}
	}

	newID := uuid.New()
	participants, _ := json.Marshal([]map[string]string{{"address": fromAddress}})
	q := fmt.Sprintf(
		`INSERT INTO %q.email_thread
			(id, subject, participants, last_message_at, message_count, state, created_at, updated_at)
		 VALUES ($1, $2, $3::jsonb, now(), 0, 'OPEN', now(), now())`,
		schema,
	)
	if _, err := pool.Exec(ctx, q, newID, subject, string(participants)); err != nil {
		return uuid.Nil, false, fmt.Errorf("create thread: %w", err)
	}
	return newID, true, nil
}

// BumpThread updates lastMessageAt/messageCount after a new message lands.
func BumpThread(
	ctx context.Context,
	pool *pgxpool.Pool,
	schema string,
	threadID uuid.UUID,
	receivedAt string,
) error {
	q := fmt.Sprintf(
		`UPDATE %q.email_thread
		 SET last_message_at = COALESCE($1::timestamptz, now()),
		     message_count = COALESCE(message_count, 0) + 1,
		     updated_at = now()
		 WHERE id = $2`,
		schema,
	)
	_, err := pool.Exec(ctx, q, emptyToNil(receivedAt), threadID)
	return err
}

func emptyToNil(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
