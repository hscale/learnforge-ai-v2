import { useEffect, useRef, useCallback } from 'react'

type EventCallback = (data: Record<string, unknown>) => void

export function useEventStream() {
  const listenersRef = useRef<Map<string, Set<EventCallback>>>(new Map())
  const esRef = useRef<EventSource | null>(null)

  useEffect(() => {
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return

    let token = ''
    try {
      const parsed = JSON.parse(tokens)
      token = parsed.accessToken?.token || ''
    } catch { return }

    if (!token) return

    const apiUrl = (import.meta as any).env?.VITE_API_URL || 'http://localhost:9090'
    const es = new EventSource(`${apiUrl}/events?token=${token}`)
    esRef.current = es

    es.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        const type = data.type as string
        const listeners = listenersRef.current.get(type)
        if (listeners) {
          listeners.forEach(cb => cb(data))
        }
      } catch { /* ignore parse errors */ }
    }

    es.onerror = () => {
      // Auto-reconnect is built into EventSource
    }

    return () => {
      es.close()
      esRef.current = null
    }
  }, [])

  const subscribe = useCallback((eventType: string, callback: EventCallback) => {
    if (!listenersRef.current.has(eventType)) {
      listenersRef.current.set(eventType, new Set())
    }
    listenersRef.current.get(eventType)!.add(callback)
    return () => {
      listenersRef.current.get(eventType)?.delete(callback)
    }
  }, [])

  return { subscribe }
}
