import { useState, useRef, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useQuery } from '@apollo/client/react'
import { client } from '../graphql/client'
import { useAIChat } from '../hooks/useAIChat'
import { useLocale } from '../hooks/useLocale'
import AIChatMessage from '../components/AIChatMessage'
import AIGreeting from '../components/AIGreeting'
import QuickActionCards from '../components/QuickActionCards'
import type { ChatMessage } from '../hooks/useAIChat'

const DASHBOARD_QUERY = gql`
  query {
    dashboardMetrics
  }
`

// Reuse speech recognition from AIChatPanel
const LOCALE_TO_BCP47: Record<string, string> = {
  en: 'en-US', vi: 'vi-VN', ja: 'ja-JP', ko: 'ko-KR',
  fr: 'fr-FR', zh: 'zh-CN', de: 'de-DE', es: 'es-ES',
}

function useSpeechRecognition() {
  const [isListening, setIsListening] = useState(false)
  const [transcript, setTranscript] = useState('')
  const recognitionRef = useRef<any>(null)
  const isSupported = typeof window !== 'undefined' &&
    ('SpeechRecognition' in window || 'webkitSpeechRecognition' in window)

  const start = useCallback((lang = 'en-US') => {
    if (!isSupported) return
    const SR = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition
    const recognition = new SR()
    recognition.continuous = true
    recognition.interimResults = true
    recognition.lang = lang
    recognition.onresult = (e: any) => {
      let final = ''
      let interim = ''
      for (let i = 0; i < e.results.length; i++) {
        if (e.results[i].isFinal) final += e.results[i][0].transcript
        else interim = e.results[i][0].transcript
      }
      setTranscript(final + interim)
    }
    recognition.onerror = () => setIsListening(false)
    recognition.onend = () => setIsListening(false)
    recognitionRef.current = recognition
    recognition.start()
    setIsListening(true)
    setTranscript('')
  }, [isSupported])

  const stop = useCallback(() => {
    recognitionRef.current?.stop()
    setIsListening(false)
  }, [])

  const clear = useCallback(() => setTranscript(''), [])

  return { isListening, transcript, start, stop, clear, isSupported }
}

export default function AIHomePage() {
  const { t, locale } = useLocale()
  const navigate = useNavigate()
  const { data } = useQuery(DASHBOARD_QUERY, { client, fetchPolicy: 'network-only' })
  const metrics = data?.dashboardMetrics || {}

  const {
    messages, isLoading, sendMessage, clearSession,
    conversations, loadConversation, refreshConversations,
    deleteConversation, renameConversation,
  } = useAIChat({ onNavigate: (route: string) => navigate(route) })

  const [input, setInput] = useState('')
  const [showHistory, setShowHistory] = useState(false)
  const [renamingId, setRenamingId] = useState<string | null>(null)
  const [renameValue, setRenameValue] = useState('')
  const renameInputRef = useRef<HTMLInputElement>(null)
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLTextAreaElement>(null)
  const { isListening, transcript, start: startListening, stop: stopListening, clear: clearTranscript, isSupported: micSupported } = useSpeechRecognition()

  // Check onboarding
  const [checkedOnboarding, setCheckedOnboarding] = useState(false)
  useEffect(() => {
    if (checkedOnboarding) return
    if (sessionStorage.getItem('bpms_onboarding_skipped')) { setCheckedOnboarding(true); return }
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) { setCheckedOnboarding(true); return }
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { setCheckedOnboarding(true); return }
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ onboardingStatus { needsOnboarding } }' }),
    })
      .then(r => r.json())
      .then(d => {
        if (d?.data?.onboardingStatus?.needsOnboarding) navigate('/onboarding', { replace: true })
        setCheckedOnboarding(true)
      })
      .catch(() => setCheckedOnboarding(true))
  }, [navigate, checkedOnboarding])

  // Auto-scroll
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  // Focus input on mount
  useEffect(() => {
    inputRef.current?.focus()
    refreshConversations()
  }, [refreshConversations])

  // Sync voice transcript
  useEffect(() => {
    if (transcript) setInput(transcript)
  }, [transcript])

  // Handle incoming AI query from command palette
  useEffect(() => {
    const handler = (e: Event) => {
      const msg = (e as CustomEvent).detail
      if (msg && typeof msg === 'string') {
        sendMessage(msg)
      }
    }
    window.addEventListener('bpms-ai-send', handler)
    return () => window.removeEventListener('bpms-ai-send', handler)
  }, [sendMessage])

  const handleSend = useCallback(() => {
    if (input.trim() && !isLoading) {
      sendMessage(input.trim())
      setInput('')
      clearTranscript()
      if (isListening) stopListening()
    }
  }, [input, isLoading, sendMessage, clearTranscript, isListening, stopListening])

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  const handleMicToggle = useCallback(() => {
    if (isListening) stopListening()
    else startListening(LOCALE_TO_BCP47[locale] || 'en-US')
  }, [isListening, startListening, stopListening, locale])

  const handleQuickAction = useCallback((message: string) => {
    sendMessage(message)
  }, [sendMessage])

  const hasMessages = messages.length > 0

  return (
    <div className="ai-home">
      {/* History sidebar toggle */}
      <div className="ai-home-toolbar">
        <button
          className="ai-home-toolbar-btn"
          onClick={() => setShowHistory(!showHistory)}
          title="History"
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
            <line x1="3" y1="6" x2="21" y2="6" />
            <line x1="3" y1="12" x2="21" y2="12" />
            <line x1="3" y1="18" x2="21" y2="18" />
          </svg>
        </button>
        <button
          className="ai-home-toolbar-btn"
          onClick={() => { clearSession(); setShowHistory(false) }}
          title={t('ai_chat_new')}
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
            <line x1="12" y1="5" x2="12" y2="19" />
            <line x1="5" y1="12" x2="19" y2="12" />
          </svg>
        </button>
      </div>

      {/* History panel */}
      {showHistory && (
        <div className="ai-home-history">
          {conversations.length === 0 ? (
            <div style={{ padding: '16px', color: 'var(--text-light)', fontSize: '13px' }}>
              {t('no_records').replace('Click "+ New" to create one.', '')}
            </div>
          ) : conversations.map(c => (
            <div key={c.id} className="ai-history-item">
              {renamingId === c.id ? (
                <form className="ai-history-rename" onSubmit={async (e) => {
                  e.preventDefault()
                  if (renameValue.trim()) await renameConversation(c.id, renameValue.trim())
                  setRenamingId(null)
                }}>
                  <input
                    ref={renameInputRef}
                    className="ai-history-rename-input"
                    value={renameValue}
                    onChange={e => setRenameValue(e.target.value)}
                    onBlur={() => setRenamingId(null)}
                    onKeyDown={e => { if (e.key === 'Escape') setRenamingId(null) }}
                    autoFocus
                  />
                </form>
              ) : (
                <button
                  className="ai-history-item-main"
                  onClick={() => { loadConversation(c.id); setShowHistory(false) }}
                >
                  <span className="ai-history-title">{c.title || 'Untitled'}</span>
                  <span className="ai-history-meta">
                    {c.messageCount} msgs · {new Date(c.updatedAt).toLocaleDateString()}
                  </span>
                </button>
              )}
              <div className="ai-history-actions">
                <button
                  className="ai-history-action-btn"
                  title="Rename"
                  onClick={(e) => { e.stopPropagation(); setRenamingId(c.id); setRenameValue(c.title || '') }}
                >
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5"><path d="M11 4H4a2 2 0 00-2 2v14a2 2 0 002 2h14a2 2 0 002-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 013 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
                </button>
                <button
                  className="ai-history-action-btn ai-history-action-btn--danger"
                  title="Delete"
                  onClick={async (e) => { e.stopPropagation(); await deleteConversation(c.id) }}
                >
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 01-2 2H7a2 2 0 01-2-2V6m3 0V4a2 2 0 012-2h4a2 2 0 012 2v2"/></svg>
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Main chat area */}
      <div className="ai-home-messages">
        {!hasMessages && (
          <div className="ai-home-welcome">
            <AIGreeting />
            <QuickActionCards metrics={metrics} onAction={handleQuickAction} />
          </div>
        )}

        {messages.map(msg => (
          <AIChatMessage key={msg.id} message={msg} />
        ))}

        {isLoading && (
          <div className="ai-msg ai-msg-assistant">
            <div className="ai-msg-bubble ai-msg-bubble-assistant ai-typing">
              <span className="ai-typing-dot" />
              <span className="ai-typing-dot" />
              <span className="ai-typing-dot" />
            </div>
          </div>
        )}
        <div ref={messagesEndRef} />
      </div>

      {/* Input area */}
      <div className="ai-home-input">
        <div className="ai-home-input-row">
          {micSupported && (
            <button
              className={`ai-home-mic-btn${isListening ? ' ai-home-mic-btn--active' : ''}`}
              onClick={handleMicToggle}
              title={isListening ? 'Stop listening' : 'Voice input'}
              type="button"
            >
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                <rect x="9" y="2" width="6" height="12" rx="3" />
                <path d="M5 10a7 7 0 0 0 14 0" />
                <line x1="12" y1="17" x2="12" y2="21" />
                <line x1="8" y1="21" x2="16" y2="21" />
              </svg>
              {isListening && <span className="ai-home-mic-pulse" />}
            </button>
          )}
          <textarea
            ref={inputRef}
            value={input}
            onChange={e => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder={isListening ? 'Listening...' : t('ai_chat_placeholder')}
            rows={1}
            disabled={isLoading}
            className="ai-home-textarea"
          />
          <button
            className="ai-home-send-btn"
            onClick={handleSend}
            disabled={!input.trim() || isLoading}
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <line x1="22" y1="2" x2="11" y2="13" />
              <polygon points="22 2 15 22 11 13 2 9 22 2" />
            </svg>
          </button>
        </div>
      </div>
    </div>
  )
}
