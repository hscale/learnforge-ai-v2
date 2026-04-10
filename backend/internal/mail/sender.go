package mail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"bpms/internal/auth"
	"bpms/internal/channel"
	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Sender delivers an outbound email draft via the channels-gateway.
// The composer creates a draft row via the metadata CRUD, then calls
// POST /mail/send with the draft id to actually put it on the wire.
type Sender struct {
	pool       *pgxpool.Pool
	bus        *event.Bus
	channelSvc *channel.Service
}

func NewSender(pool *pgxpool.Pool, bus *event.Bus, channelSvc *channel.Service) *Sender {
	return &Sender{pool: pool, bus: bus, channelSvc: channelSvc}
}

// SetChannelService lets the caller wire the channels-gateway client after
// construction — useful in main.go where the Sender is created before the
// channel.Service is instantiated.
func (s *Sender) SetChannelService(c *channel.Service) {
	s.channelSvc = c
}

type sendRequest struct {
	MessageID string `json:"messageId"`
}

type sendResponse struct {
	Status    string `json:"status"`
	MessageID string `json:"messageId"`
	Error     string `json:"error,omitempty"`
}

// ServeHTTP implements POST /mail/send.
func (s *Sender) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	workspaceStr := auth.WorkspaceIDFromCtx(ctx)
	if workspaceStr == "" {
		writeJSON(w, http.StatusUnauthorized, sendResponse{Status: "error", Error: "no workspace context"})
		return
	}
	workspaceID, err := uuid.Parse(workspaceStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, sendResponse{Status: "error", Error: "invalid workspace id"})
		return
	}

	var req sendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MessageID == "" {
		writeJSON(w, http.StatusBadRequest, sendResponse{Status: "error", Error: "messageId required"})
		return
	}
	msgID, err := uuid.Parse(req.MessageID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, sendResponse{Status: "error", Error: "invalid messageId"})
		return
	}

	result, sendErr := s.Send(ctx, workspaceID, msgID)
	status := http.StatusOK
	if sendErr != nil {
		result.Error = sendErr.Error()
		result.Status = "error"
		status = http.StatusInternalServerError
	}
	writeJSON(w, status, result)
}

// Send resolves the draft row, looks up its account/channel, dispatches
// through the channels-gateway, and updates the row status. Auto-link and
// thread bookkeeping run on the outbound path too so the sent message
// appears in the Sent folder immediately.
func (s *Sender) Send(ctx context.Context, workspaceID, messageID uuid.UUID) (sendResponse, error) {
	resp := sendResponse{MessageID: messageID.String()}

	schema, err := s.schemaFor(ctx, workspaceID)
	if err != nil {
		return resp, fmt.Errorf("lookup schema: %w", err)
	}

	type draft struct {
		AccountID    *uuid.UUID
		ThreadID     uuid.UUID
		InReplyTo    *string
		FromAddress  string
		ToAddresses  []byte
		CcAddresses  []byte
		BccAddresses []byte
		Subject      string
		BodyText     string
		BodyHTML     string
	}
	var d draft
	selectSQL := fmt.Sprintf(
		`SELECT account_id, thread_id, in_reply_to, from_address,
			coalesce(to_addresses::text,'[]')::bytea,
			coalesce(cc_addresses::text,'[]')::bytea,
			coalesce(bcc_addresses::text,'[]')::bytea,
			coalesce(subject,''), coalesce(body_text,''), coalesce(body_html,'')
		 FROM %q.email_message WHERE id = $1`, schema)
	row := s.pool.QueryRow(ctx, selectSQL, messageID)
	if err := row.Scan(&d.AccountID, &d.ThreadID, &d.InReplyTo, &d.FromAddress,
		&d.ToAddresses, &d.CcAddresses, &d.BccAddresses,
		&d.Subject, &d.BodyText, &d.BodyHTML); err != nil {
		return resp, fmt.Errorf("load draft: %w", err)
	}

	var to, cc, bcc []string
	_ = json.Unmarshal(d.ToAddresses, &to)
	_ = json.Unmarshal(d.CcAddresses, &cc)
	_ = json.Unmarshal(d.BccAddresses, &bcc)
	if len(to) == 0 {
		return resp, fmt.Errorf("no recipient")
	}

	channelInstanceID, err := s.channelInstanceFor(ctx, schema, d.AccountID, d.FromAddress)
	if err != nil {
		s.markFailed(ctx, schema, messageID, err.Error())
		return resp, err
	}
	if s.channelSvc == nil {
		s.markFailed(ctx, schema, messageID, "channels gateway not configured")
		return resp, fmt.Errorf("channels gateway not configured")
	}

	payload := map[string]interface{}{
		"channel_type":        "email",
		"channel_instance_id": channelInstanceID,
		"tenant_id":           workspaceID.String(),
		"message": map[string]interface{}{
			"recipient": to[0],
			"to":        to,
			"cc":        cc,
			"bcc":       bcc,
			"subject":   d.Subject,
			"content":   d.BodyText,
			"html":      d.BodyHTML,
			"in_reply_to": derefString(d.InReplyTo),
		},
	}
	if _, err := s.channelSvc.SendMessage(ctx, payload); err != nil {
		s.markFailed(ctx, schema, messageID, err.Error())
		return resp, fmt.Errorf("gateway: %w", err)
	}

	updSQL := fmt.Sprintf(
		`UPDATE %q.email_message SET status = 'SENT', sent_at = $1, updated_at = now() WHERE id = $2`,
		schema)
	if _, err := s.pool.Exec(ctx, updSQL, time.Now().UTC(), messageID); err != nil {
		return resp, fmt.Errorf("mark sent: %w", err)
	}
	_ = BumpThread(ctx, s.pool, schema, d.ThreadID, time.Now().UTC().Format(time.RFC3339))

	_ = s.bus.Publish(ctx, event.Event{
		Type:        event.EmailSent,
		WorkspaceID: workspaceID,
		ObjectName:  "email_message",
		RecordID:    messageID,
		Data: map[string]interface{}{
			"message_id":  messageID.String(),
			"thread_id":   d.ThreadID.String(),
			"subject":     d.Subject,
			"to":          to,
			"from":        d.FromAddress,
		},
	})

	resp.Status = "sent"
	return resp, nil
}

// channelInstanceFor resolves the channels-gateway instance that should carry
// this outbound message. Prefer the draft's account, fall back to any email
// account owned by the same from_address, then any email channel in the
// workspace. Returns an error if nothing is linkable.
func (s *Sender) channelInstanceFor(ctx context.Context, schema string, accountID *uuid.UUID, fromAddr string) (string, error) {
	if accountID != nil {
		q := fmt.Sprintf(`SELECT channel_instance_id FROM %q.email_account WHERE id = $1`, schema)
		var cid string
		if err := s.pool.QueryRow(ctx, q, *accountID).Scan(&cid); err == nil && cid != "" {
			return cid, nil
		}
	}
	if fromAddr != "" {
		q := fmt.Sprintf(
			`SELECT channel_instance_id FROM %q.email_account WHERE lower(email_address) = $1 LIMIT 1`,
			schema)
		var cid string
		if err := s.pool.QueryRow(ctx, q, fromAddr).Scan(&cid); err == nil && cid != "" {
			return cid, nil
		}
	}
	return "", fmt.Errorf("no email account configured for %s", fromAddr)
}

func (s *Sender) markFailed(ctx context.Context, schema string, messageID uuid.UUID, reason string) {
	updSQL := fmt.Sprintf(
		`UPDATE %q.email_message SET status = 'FAILED', ingest_warning = $1, updated_at = now() WHERE id = $2`,
		schema)
	_, _ = s.pool.Exec(ctx, updSQL, reason, messageID)
}

func (s *Sender) schemaFor(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	var schema string
	err := s.pool.QueryRow(ctx,
		`SELECT database_schema FROM core.workspace WHERE id = $1`,
		workspaceID).Scan(&schema)
	return schema, err
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
