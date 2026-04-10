package mail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Ingester subscribes to ChannelMessageReceived events from the channels
// gateway and persists email messages into the workspace's email_thread /
// email_message / email_attachment tables.
type Ingester struct {
	pool *pgxpool.Pool
	bus  *event.Bus
}

// NewIngester constructs an Ingester. Call Register() to start receiving events.
func NewIngester(pool *pgxpool.Pool, bus *event.Bus) *Ingester {
	return &Ingester{pool: pool, bus: bus}
}

// Register subscribes the ingester to channel message events.
func (i *Ingester) Register() {
	i.bus.Subscribe(event.ChannelMessageReceived, i.handle)
}

func (i *Ingester) handle(ctx context.Context, evt event.Event) {
	channelType, _ := evt.Data["channel_type"].(string)
	if channelType != "email" {
		return
	}
	if err := i.ingest(ctx, evt); err != nil {
		log.Printf("mail.Ingester: %v", err)
	}
}

func (i *Ingester) ingest(ctx context.Context, evt event.Event) error {
	schema, err := i.schemaFor(ctx, evt.WorkspaceID)
	if err != nil {
		return fmt.Errorf("lookup schema: %w", err)
	}

	if !i.emailModuleInstalled(ctx, schema) {
		return nil
	}

	channelInstanceID, _ := evt.Data["channel_instance_id"].(string)
	if channelInstanceID != "" && !i.channelIngestEnabled(ctx, schema, channelInstanceID) {
		return nil
	}

	msg, _ := evt.Data["message"].(map[string]interface{})
	sender, _ := evt.Data["sender"].(map[string]interface{})
	if msg == nil {
		return fmt.Errorf("webhook missing 'message' key")
	}

	fromRaw := ""
	if sender != nil {
		fromRaw = AsString(sender, "address")
		if fromRaw == "" {
			fromRaw = AsString(sender, "email")
		}
	}
	if fromRaw == "" {
		fromRaw = AsString(msg, "from")
	}
	fromAddr := NormalizeAddress(fromRaw)
	fromName := ""
	if sender != nil {
		fromName = AsString(sender, "display_name")
	}
	if fromName == "" {
		fromName = DisplayName(fromRaw)
	}

	subject := DecodeHeader(AsString(msg, "subject"))
	bodyText := AsString(msg, "content")
	if bodyText == "" {
		bodyText = AsString(msg, "text")
	}
	bodyHTML := AsString(msg, "html")
	if bodyHTML != "" {
		bodyHTML = SanitizeHTML(bodyHTML)
	}
	if bodyText == "" && bodyHTML != "" {
		bodyText = StripHTML(bodyHTML)
	}
	snippet := Snippet(bodyText, 140)

	messageIDHeader := AsString(msg, "message_id")
	inReplyTo := AsString(msg, "in_reply_to")
	references := AsString(msg, "references")
	toAddrs := AsStringSlice(msg["to"])
	ccAddrs := AsStringSlice(msg["cc"])
	receivedAt := AsString(msg, "received_at")
	if receivedAt == "" {
		receivedAt = time.Now().UTC().Format(time.RFC3339)
	}

	// Walk References (most-recent last per RFC) reversed, then In-Reply-To.
	refs := ParseReferences(references)
	reversed := make([]string, 0, len(refs)+1)
	for j := len(refs) - 1; j >= 0; j-- {
		reversed = append(reversed, refs[j])
	}
	if inReplyTo != "" {
		reversed = append(reversed, inReplyTo)
	}
	threadID, newThread, err := ResolveThread(ctx, i.pool, schema, reversed, subject, fromAddr)
	if err != nil {
		return err
	}

	// Resolve CRM links before the insert so person/company are set atomically.
	// Best-effort per FR-008 — failures are swallowed on purpose.
	linked, _ := AutoLinkSender(ctx, i.pool, schema, fromAddr)

	msgID := uuid.New()
	toJSON, _ := json.Marshal(toAddrs)
	ccJSON, _ := json.Marshal(ccAddrs)
	insertSQL := fmt.Sprintf(
		`INSERT INTO %q.email_message (
			id, thread_id, direction, status, message_id, in_reply_to, references_header,
			from_address, from_name, to_addresses, cc_addresses, subject,
			body_text, body_html, snippet, received_at, is_read, is_starred,
			person_id, company_id, created_at, updated_at
		) VALUES (
			$1, $2, 'INBOUND', 'RECEIVED', $3, $4, $5,
			$6, $7, $8::jsonb, $9::jsonb, $10,
			$11, $12, $13, $14::timestamptz, false, false,
			$15, $16, now(), now()
		)`, schema)
	_, err = i.pool.Exec(ctx, insertSQL,
		msgID, threadID, nilIfEmpty(messageIDHeader), nilIfEmpty(inReplyTo), nilIfEmpty(references),
		fromAddr, fromName, string(toJSON), string(ccJSON), subject,
		bodyText, bodyHTML, snippet, receivedAt,
		linked.PersonID, linked.CompanyID,
	)
	if err != nil {
		// Unique-constraint violation on message_id means we already ingested
		// this delivery (webhook replay, IMAP IDLE re-fetch) — no-op.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil
		}
		return fmt.Errorf("insert email_message: %w", err)
	}

	if err := i.writeAttachments(ctx, schema, evt.WorkspaceID, msgID, msg); err != nil {
		log.Printf("mail.Ingester: attachments: %v", err)
	}

	// Backfill thread relations from the CRM link when the thread was
	// newly created or hasn't been tied to a CRM record yet.
	if linked.PersonID != nil || linked.CompanyID != nil {
		threadSQL := fmt.Sprintf(
			`UPDATE %q.email_thread
			 SET person_id = COALESCE(person_id, $1),
			     company_id = COALESCE(company_id, $2)
			 WHERE id = $3`, schema)
		_, _ = i.pool.Exec(ctx, threadSQL, linked.PersonID, linked.CompanyID, threadID)
	}

	_ = BumpThread(ctx, i.pool, schema, threadID, receivedAt)

	_ = i.bus.Publish(ctx, event.Event{
		Type:        event.EmailReceived,
		WorkspaceID: evt.WorkspaceID,
		ObjectName:  "email_message",
		RecordID:    msgID,
		Data: map[string]interface{}{
			"message_id":   msgID.String(),
			"thread_id":    threadID.String(),
			"from_address": fromAddr,
			"subject":      subject,
			"person_id":    uuidStr(linked.PersonID),
			"company_id":   uuidStr(linked.CompanyID),
		},
	})
	if newThread {
		_ = i.bus.Publish(ctx, event.Event{
			Type:        event.EmailThreadStarted,
			WorkspaceID: evt.WorkspaceID,
			ObjectName:  "email_thread",
			RecordID:    threadID,
			Data: map[string]interface{}{
				"thread_id":    threadID.String(),
				"subject":      subject,
				"from_address": fromAddr,
			},
		})
	}

	return nil
}

func (i *Ingester) writeAttachments(
	ctx context.Context,
	schema string,
	workspaceID, messageID uuid.UUID,
	msg map[string]interface{},
) error {
	rawAtts, _ := msg["attachments"].([]interface{})
	if len(rawAtts) == 0 {
		return nil
	}
	recs := make([]*AttachmentRecord, 0, len(rawAtts))
	payloads := make([][]byte, 0, len(rawAtts))
	for _, r := range rawAtts {
		m, _ := r.(map[string]interface{})
		if m == nil {
			continue
		}
		rec := &AttachmentRecord{
			ID:          uuid.New(),
			Filename:    AsString(m, "filename"),
			ContentType: AsString(m, "content_type"),
			ContentID:   AsString(m, "content_id"),
		}
		if sz, ok := m["size_bytes"].(float64); ok {
			rec.SizeBytes = int(sz)
		}
		if b, ok := m["is_inline"].(bool); ok {
			rec.IsInline = b
		}
		data := DecodeAttachmentBytes(AsString(m, "data_base64"))
		recs = append(recs, rec)
		payloads = append(payloads, data)
	}
	wrote, writeErr := WriteAttachments(workspaceID, messageID, recs, payloads)
	if !wrote {
		upd := fmt.Sprintf(`UPDATE %q.email_message SET ingest_warning = $1 WHERE id = $2`, schema)
		_, _ = i.pool.Exec(ctx, upd, "attachments_skipped", messageID)
	}
	for _, rec := range recs {
		insSQL := fmt.Sprintf(
			`INSERT INTO %q.email_attachment (
				id, message_id, filename, content_type, size_bytes, is_inline, content_id, file_path, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now(), now())`, schema)
		_, err := i.pool.Exec(ctx, insSQL,
			rec.ID, messageID, rec.Filename, rec.ContentType, rec.SizeBytes, rec.IsInline,
			nilIfEmpty(rec.ContentID), nilIfEmpty(rec.FilePath),
		)
		if err != nil {
			log.Printf("mail.Ingester: insert attachment %s: %v", rec.ID, err)
		}
	}
	return writeErr
}

func (i *Ingester) schemaFor(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	var schema string
	err := i.pool.QueryRow(ctx,
		`SELECT database_schema FROM core.workspace WHERE id = $1`,
		workspaceID).Scan(&schema)
	return schema, err
}

func (i *Ingester) emailModuleInstalled(ctx context.Context, schema string) bool {
	var one int
	err := i.pool.QueryRow(ctx,
		`SELECT 1 FROM information_schema.tables WHERE table_schema = $1 AND table_name = 'email_message' LIMIT 1`,
		schema).Scan(&one)
	return err == nil
}

func (i *Ingester) channelIngestEnabled(ctx context.Context, schema, channelInstanceID string) bool {
	q := fmt.Sprintf(
		`SELECT ingest_enabled FROM %q.email_account WHERE channel_instance_id = $1 LIMIT 1`,
		schema)
	var enabled bool
	err := i.pool.QueryRow(ctx, q, channelInstanceID).Scan(&enabled)
	if err != nil {
		// No account row yet — default to enabled so the first inbound lands
		// and the admin can decide on the toggle from the account UI.
		return true
	}
	return enabled
}

func nilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func uuidStr(u *uuid.UUID) string {
	if u == nil {
		return ""
	}
	return u.String()
}
