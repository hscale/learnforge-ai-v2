package mail

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// MaxAttachmentBytes is the maximum total attachment payload we persist
// to disk per message. Matches the channels-gateway default.
const MaxAttachmentBytes = 25 * 1024 * 1024

// StorageRoot is where email attachments live on disk. Production deploys
// should mount this on backed-up storage.
var StorageRoot = "/var/bpms/storage/email"

// AttachmentRecord is one attachment as received from the gateway and
// normalized by the ingest service.
type AttachmentRecord struct {
	ID          uuid.UUID
	Filename    string
	ContentType string
	SizeBytes   int
	IsInline    bool
	ContentID   string
	// FilePath is populated after WriteAttachments if the message fit under the ceiling.
	FilePath string
}

// SanitizeFilename makes a filename safe to use as a path segment.
// Strips path separators, control characters, and caps length at 200.
func SanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "file"
	}
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		"..", "_",
		"\x00", "_",
		"\n", "_",
		"\r", "_",
		"\t", "_",
	)
	name = replacer.Replace(name)
	// Strip any remaining control runes
	var b strings.Builder
	for _, r := range name {
		if r < 32 || r == 127 {
			continue
		}
		b.WriteRune(r)
	}
	name = b.String()
	if len(name) > 200 {
		name = name[:200]
	}
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	return name
}

// BuildAttachmentPath returns the absolute on-disk path where an
// attachment belongs, under the workspace and message directory.
func BuildAttachmentPath(workspaceID, messageID, attachmentID uuid.UUID, filename string) string {
	dir := filepath.Join(StorageRoot, workspaceID.String(), messageID.String())
	return filepath.Join(dir, attachmentID.String()+"__"+SanitizeFilename(filename))
}

// WriteAttachments writes attachment bytes to disk, enforcing the per-message
// total size ceiling. If the total exceeds the ceiling, ALL attachments for
// this message are skipped (metadata rows will be written with FilePath="").
// Returns true when bytes were written.
func WriteAttachments(workspaceID, messageID uuid.UUID, records []*AttachmentRecord, payloads [][]byte) (wrote bool, err error) {
	total := 0
	for _, p := range payloads {
		total += len(p)
	}
	if total > MaxAttachmentBytes {
		return false, nil
	}
	dir := filepath.Join(StorageRoot, workspaceID.String(), messageID.String())
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return false, fmt.Errorf("mkdir %s: %w", dir, err)
	}
	for i, rec := range records {
		if i >= len(payloads) {
			break
		}
		path := BuildAttachmentPath(workspaceID, messageID, rec.ID, rec.Filename)
		if err := os.WriteFile(path, payloads[i], 0o640); err != nil {
			return false, fmt.Errorf("write %s: %w", path, err)
		}
		rec.FilePath = path
	}
	return true, nil
}

// DecodeAttachmentBytes decodes a base64-encoded attachment payload from the
// webhook. Returns nil on empty or invalid input.
func DecodeAttachmentBytes(encoded string) []byte {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil
	}
	return b
}
