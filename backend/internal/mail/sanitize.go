package mail

import (
	"strings"
	"sync"

	"github.com/microcosm-cc/bluemonday"
)

var (
	sanitizePolicy *bluemonday.Policy
	policyOnce     sync.Once
)

// htmlPolicy returns a UGC-like policy tuned for rendering email HTML safely.
// Disallows scripts, event handlers, iframes, and anything that can make
// an outbound network request other than explicit image sources.
func htmlPolicy() *bluemonday.Policy {
	policyOnce.Do(func() {
		p := bluemonday.UGCPolicy()
		// Allow img src but only for http(s) and cid: (inline images); block javascript:
		p.AllowImages()
		p.AllowStandardURLs()
		// Force safe link targets
		p.RequireNoReferrerOnLinks(true)
		p.RequireCrossOriginAnonymous(true)
		// Tables for HTML email layouts
		p.AllowTables()
		// Allow a conservative style attribute for common inline formatting
		p.AllowAttrs("style").OnElements("span", "div", "p", "td", "th", "a", "pre", "blockquote")
		sanitizePolicy = p
	})
	return sanitizePolicy
}

// SanitizeHTML removes scripts, event handlers, and hostile markup.
// Returns sanitized HTML safe to store in email_message.body_html.
func SanitizeHTML(in string) string {
	if in == "" {
		return ""
	}
	return htmlPolicy().Sanitize(in)
}

// StripHTML produces a plain-text fallback from an HTML body. Used when the
// gateway delivered only an HTML body and we need a body_text value.
func StripHTML(in string) string {
	if in == "" {
		return ""
	}
	var b strings.Builder
	inTag := false
	for _, r := range in {
		switch r {
		case '<':
			inTag = true
		case '>':
			inTag = false
		default:
			if !inTag {
				b.WriteRune(r)
			}
		}
	}
	return strings.TrimSpace(b.String())
}
