import DOMPurify from 'dompurify'

// Render-side sanitization policy for email bodies and any other
// untrusted HTML. The backend also sanitizes with bluemonday before
// storing (double-pass) — this is the second line of defense.
export function sanitizeEmailHtml(html: string | null | undefined): string {
  if (!html) return ''
  return DOMPurify.sanitize(html, {
    USE_PROFILES: { html: true },
    FORBID_TAGS: ['script', 'style', 'iframe', 'object', 'embed'],
  })
}
