import { useState, useCallback, useRef } from 'react'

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

interface UseAIChatReturn {
  messages: ChatMessage[]
  isLoading: boolean
  sendMessage: (text: string) => void
  clearSession: () => void
  hasUnread: boolean
  markRead: () => void
}

export function useAIChat(): UseAIChatReturn {
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [hasUnread, setHasUnread] = useState(false)
  const sessionIdRef = useRef<string | null>(
    sessionStorage.getItem('bpms_ai_session')
  )
  const abortRef = useRef<AbortController | null>(null)
  const msgIdCounter = useRef(0)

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
      const tokens = localStorage.getItem('bpms_tokens')
      if (!tokens) throw new Error('Not authenticated')
      const token = JSON.parse(tokens).accessToken?.token
      if (!token) throw new Error('No access token')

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

  return { messages, isLoading, sendMessage, clearSession, hasUnread, markRead }
}
