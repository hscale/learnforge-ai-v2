import { useState, useCallback, useRef, useEffect } from 'react'
import { getValidToken } from '../graphql/client'

export interface ChatMessage {
  id: string
  type: 'user' | 'assistant' | 'tool_start' | 'tool_result' | 'error' | 'welcome'
  content: string
  tool?: string
  toolInput?: any
  toolResult?: any
  toolSuccess?: boolean
  timestamp: number
}

export interface ConversationSummary {
  id: string
  title: string
  messageCount: number
  toolCallCount: number
  updatedAt: string
}

interface UseAIChatOptions {
  onNavigate?: (route: string) => void
}

interface UseAIChatReturn {
  messages: ChatMessage[]
  isLoading: boolean
  sendMessage: (text: string) => void
  clearSession: () => void
  hasUnread: boolean
  markRead: () => void
  conversations: ConversationSummary[]
  loadConversation: (id: string) => void
  refreshConversations: () => void
  deleteConversation: (id: string) => Promise<boolean>
  renameConversation: (id: string, title: string) => Promise<boolean>
}

function parseDBMessages(messages: any[]): ChatMessage[] {
  return messages.map((m: any, i: number) => {
    let content = ''
    if (typeof m.content === 'string') {
      content = m.content
    } else if (m.content && typeof m.content === 'object') {
      // JSONB object (e.g., {} for tool messages) — stringify or ignore
      const str = JSON.stringify(m.content)
      content = str === '{}' ? '' : str
    }

    const type: ChatMessage['type'] =
      m.role === 'tool_call' ? 'tool_start' :
      m.role === 'tool_result' ? 'tool_result' :
      m.role === 'user' ? 'user' :
      m.role === 'assistant' ? 'assistant' : 'assistant'

    return {
      id: `db-${i}`,
      type,
      content,
      tool: m.toolName || undefined,
      toolInput: m.toolInput || undefined,
      toolResult: m.toolOutput || undefined,
      toolSuccess: m.toolSuccess ?? undefined,
      timestamp: new Date(m.createdAt).getTime(),
    }
  })
}

function getAuthHeaders(): Record<string, string> {
  // Sync helper for non-critical fetches (conversation list/load).
  // These will retry on next refresh if token is stale.
  const tokens = localStorage.getItem('bpms_tokens')
  if (!tokens) return {}
  try {
    const token = JSON.parse(tokens).accessToken?.token
    return token ? { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' } : {}
  } catch { return {} }
}

export function useAIChat(options?: UseAIChatOptions): UseAIChatReturn {
  const onNavigateRef = useRef(options?.onNavigate)
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [hasUnread, setHasUnread] = useState(false)
  const [conversations, setConversations] = useState<ConversationSummary[]>([])
  const sessionIdRef = useRef<string | null>(
    sessionStorage.getItem('bpms_ai_session')
  )
  const abortRef = useRef<AbortController | null>(null)
  const initRef = useRef(false)
  const msgIdCounter = useRef(0)

  // Keep onNavigate ref in sync
  useEffect(() => {
    onNavigateRef.current = options?.onNavigate
  }, [options?.onNavigate])

  const nextId = () => `msg-${++msgIdCounter.current}-${Date.now()}`

  const sendMessage = useCallback(async (text: string) => {
    if (!text.trim() || isLoading) return

    // Add user message
    const userMsg: ChatMessage = {
      id: nextId(),
      type: 'user',
      content: text,
      timestamp: Date.now(),
    }
    setMessages(prev => [...prev, userMsg])
    setIsLoading(true)

    // Abort previous request if any
    if (abortRef.current) abortRef.current.abort()
    const controller = new AbortController()
    abortRef.current = controller

    try {
      const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
      const token = await getValidToken()
      if (!token) throw new Error('Not authenticated')

      const response = await fetch(`${API_URL}/ai/chat`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`,
        },
        body: JSON.stringify({
          message: text,
          session_id: sessionIdRef.current || undefined,
        }),
        signal: controller.signal,
      })

      if (!response.ok) {
        const err = await response.json().catch(() => ({ error: 'Request failed' }))
        throw new Error(err.error || `HTTP ${response.status}`)
      }

      // Parse SSE stream
      const reader = response.body?.getReader()
      if (!reader) throw new Error('No response body')

      const decoder = new TextDecoder()
      let buffer = ''
      let assistantId = nextId()
      let assistantText = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() || ''

        for (const line of lines) {
          if (line.startsWith('event: ')) {
            const eventType = line.slice(7).trim()
            // Next line should be data
            continue
          }
          if (!line.startsWith('data: ')) continue

          const dataStr = line.slice(6)
          let data: any
          try {
            data = JSON.parse(dataStr)
          } catch {
            continue
          }

          // Determine event type from the data content
          if (data.session_id) {
            sessionIdRef.current = data.session_id
            sessionStorage.setItem('bpms_ai_session', data.session_id)
            continue
          }

          if (data.text !== undefined) {
            // text_delta
            assistantText += data.text
            setMessages(prev => {
              const existing = prev.find(m => m.id === assistantId)
              if (existing) {
                return prev.map(m =>
                  m.id === assistantId ? { ...m, content: assistantText } : m
                )
              }
              return [...prev, {
                id: assistantId,
                type: 'assistant' as const,
                content: assistantText,
                timestamp: Date.now(),
              }]
            })
            setHasUnread(true)
            continue
          }

          if (data.tool && data.input !== undefined) {
            // tool_start
            setMessages(prev => [...prev, {
              id: nextId(),
              type: 'tool_start' as const,
              content: '',
              tool: data.tool,
              toolInput: data.input,
              timestamp: Date.now(),
            }])
            continue
          }

          if (data.tool && (data.result !== undefined || data.error !== undefined)) {
            // tool_result
            setMessages(prev => [...prev, {
              id: nextId(),
              type: 'tool_result' as const,
              content: '',
              tool: data.tool,
              toolResult: data.result || data.error,
              toolSuccess: data.success ?? false,
              timestamp: Date.now(),
            }])

            // Handle navigate_ui: trigger frontend navigation
            if (data.tool === 'navigate_ui' && data.success && data.result?.route) {
              onNavigateRef.current?.(data.result.route)
            }

            // Reset assistant for next text block
            assistantId = nextId()
            assistantText = ''
            continue
          }

          if (data.message && data.recoverable !== undefined) {
            // error event
            setMessages(prev => [...prev, {
              id: nextId(),
              type: 'error' as const,
              content: data.message,
              timestamp: Date.now(),
            }])
            continue
          }
        }
      }
    } catch (err: any) {
      if (err.name === 'AbortError') return
      setMessages(prev => [...prev, {
        id: nextId(),
        type: 'error' as const,
        content: err.message || 'Something went wrong',
        timestamp: Date.now(),
      }])
    } finally {
      setIsLoading(false)
      abortRef.current = null
    }
  }, [isLoading])

  const clearSession = useCallback(() => {
    sessionIdRef.current = null
    sessionStorage.removeItem('bpms_ai_session')
    setMessages([])
    setHasUnread(false)
  }, [])

  const markRead = useCallback(() => {
    setHasUnread(false)
  }, [])

  // Load most recent conversation on mount
  useEffect(() => {
    if (initRef.current) return
    initRef.current = true
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const headers = getAuthHeaders()
    if (!headers.Authorization) return

    fetch(`${API_URL}/ai/conversations/recent`, { headers })
      .then(r => r.ok ? r.json() : null)
      .then(data => {
        if (!data?.conversation || !data.messages?.length) return
        sessionIdRef.current = data.conversation.id
        sessionStorage.setItem('bpms_ai_session', data.conversation.id)
        setMessages(parseDBMessages(data.messages))
      })
      .catch(() => {})
  }, [])

  // Fetch conversation list
  const refreshConversations = useCallback(() => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const headers = getAuthHeaders()
    if (!headers.Authorization) return
    fetch(`${API_URL}/ai/conversations`, { headers })
      .then(r => r.ok ? r.json() : null)
      .then(data => {
        if (data?.conversations) setConversations(data.conversations)
      })
      .catch(() => {})
  }, [])

  // Load a specific conversation by ID
  const loadConversation = useCallback((convId: string) => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const headers = getAuthHeaders()
    if (!headers.Authorization) return
    fetch(`${API_URL}/ai/conversations/${convId}`, { headers })
      .then(r => r.ok ? r.json() : null)
      .then(data => {
        if (!data?.messages) return
        sessionIdRef.current = convId
        sessionStorage.setItem('bpms_ai_session', convId)
        setMessages(parseDBMessages(data.messages))
      })
      .catch(e => console.error('loadConversation error:', e))
  }, [])

  const deleteConversation = useCallback(async (convId: string): Promise<boolean> => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const headers = getAuthHeaders()
    if (!headers.Authorization) return false
    try {
      const r = await fetch(`${API_URL}/ai/conversations/${convId}`, { method: 'DELETE', headers })
      if (!r.ok) return false
      // If deleting current session, clear it
      if (sessionIdRef.current === convId) {
        sessionIdRef.current = null
        sessionStorage.removeItem('bpms_ai_session')
        setMessages([])
      }
      setConversations(prev => prev.filter(c => c.id !== convId))
      return true
    } catch { return false }
  }, [])

  const renameConversation = useCallback(async (convId: string, title: string): Promise<boolean> => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const headers = { ...getAuthHeaders(), 'Content-Type': 'application/json' }
    if (!headers.Authorization) return false
    try {
      const r = await fetch(`${API_URL}/ai/conversations/${convId}`, {
        method: 'PATCH', headers, body: JSON.stringify({ title }),
      })
      if (!r.ok) return false
      setConversations(prev => prev.map(c => c.id === convId ? { ...c, title } : c))
      return true
    } catch { return false }
  }, [])

  return {
    messages, isLoading, sendMessage, clearSession,
    hasUnread, markRead,
    conversations, loadConversation, refreshConversations,
    deleteConversation, renameConversation,
  }
}
