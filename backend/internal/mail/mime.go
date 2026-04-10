// Package mail ingests email messages delivered from the channels-gateway,
// persists them as metadata-driven email_thread / email_message / email_attachment
// rows, and auto-links them to CRM records.
//
// The package is intentionally lean: the heavy MIME parsing lives in the
// Rust channels-gateway, which forwards a normalized payload. This package
// normalizes headers, resolves threading, sanitizes HTML, stores attachments,
// and writes rows via direct SQL against the workspace schema.
package mail

import (
	"fmt"
	"mime"
	"net/mail"
	"strings"
)

// NormalizeAddress lowercases the local part and domain, strips angle brackets,
// and trims whitespace. Returns the empty string for an unparseable input.
func NormalizeAddress(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// Try full parse first (handles "Alice <alice@example.com>")
	if addr, err := mail.ParseAddress(raw); err == nil {
		return strings.ToLower(addr.Address)
	}
	// Fall back to trimming brackets
	raw = strings.TrimPrefix(raw, "<")
	raw = strings.TrimSuffix(raw, ">")
	if _, err := mail.ParseAddress(raw); err == nil {
		return strings.ToLower(raw)
	}
	return ""
}

// DisplayName extracts the friendly display name from a raw address string,
// falling back to the local part if no friendly name is present.
func DisplayName(raw string) string {
	if addr, err := mail.ParseAddress(raw); err == nil {
		if addr.Name != "" {
			return addr.Name
		}
		parts := strings.SplitN(addr.Address, "@", 2)
		return parts[0]
	}
	return ""
}

// DecodeHeader decodes RFC 2047 encoded-word subject lines and similar headers.
// Returns the input unchanged on any decoding failure.
func DecodeHeader(s string) string {
	if s == "" {
		return ""
	}
	dec := new(mime.WordDecoder)
	out, err := dec.DecodeHeader(s)
	if err != nil {
		return s
	}
	return out
}

// DomainOf returns the domain portion of a normalized email address,
// or the empty string if the address has no '@'.
func DomainOf(addr string) string {
	idx := strings.LastIndex(addr, "@")
	if idx < 0 || idx == len(addr)-1 {
		return ""
	}
	return addr[idx+1:]
}

// ParseAddressList accepts a comma-separated address header value and
// returns a slice of normalized addresses. Empty and unparseable entries
// are skipped.
func ParseAddressList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	addrs, err := mail.ParseAddressList(raw)
	if err != nil {
		// Fall back to splitting on commas
		parts := strings.Split(raw, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			n := NormalizeAddress(p)
			if n != "" {
				out = append(out, n)
			}
		}
		return out
	}
	out := make([]string, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, strings.ToLower(a.Address))
	}
	return out
}

// ParseReferences returns the list of RFC 5322 Message-IDs contained in a
// References header value, in original order. Each returned entry includes
// the surrounding angle brackets (as they appear on the wire).
func ParseReferences(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	fields := strings.Fields(raw)
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if strings.HasPrefix(f, "<") && strings.HasSuffix(f, ">") && len(f) > 2 {
			out = append(out, f)
		}
	}
	return out
}

// Snippet returns the first `max` runes of the plain-text body with
// whitespace collapsed. Rune-aware truncation keeps non-ASCII bodies
// (Vietnamese, Japanese, emoji) from being sliced mid-codepoint.
func Snippet(body string, max int) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	var b strings.Builder
	lastSpace := true
	for _, r := range body {
		if r == '\n' || r == '\r' || r == '\t' || r == ' ' {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	runes := []rune(strings.TrimSpace(b.String()))
	if len(runes) > max {
		return string(runes[:max])
	}
	return string(runes)
}

// AsStringSlice converts an arbitrary JSON-decoded value to a []string.
// Used when unpacking `to`/`cc`/`bcc` fields from the webhook payload.
func AsStringSlice(v interface{}) []string {
	switch val := v.(type) {
	case []string:
		return val
	case []interface{}:
		out := make([]string, 0, len(val))
		for _, e := range val {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		return ParseAddressList(val)
	default:
		return nil
	}
}

// AsString pulls a string from a map[string]interface{} payload, returning "" if absent.
func AsString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// ErrUnparseable is returned when an input address cannot be normalized at all.
var ErrUnparseable = fmt.Errorf("unparseable address")
