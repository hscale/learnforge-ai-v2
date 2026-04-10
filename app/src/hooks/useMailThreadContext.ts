import { useLocation } from 'react-router-dom'

// Returns the email thread id when the current route is /mail/:folder/:threadId,
// otherwise null. Used by the AI chat panel to attach a thread-scoped context
// hint so "summarize this" and "draft a reply" resolve to the active thread.
export function useMailThreadContext(): string | null {
  const { pathname } = useLocation()
  const match = pathname.match(/^\/mail\/[^/]+\/([^/]+)\/?$/)
  return match ? match[1] : null
}
