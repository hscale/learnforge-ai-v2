import { useState, useRef, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAIChat } from '../hooks/useAIChat'
import { useLocale } from '../hooks/useLocale'
import { useMailThreadContext } from '../hooks/useMailThreadContext'
import AIChatMessage from './AIChatMessage'
import type { ChatMessage, ConversationSummary } from '../hooks/useAIChat'

// ── SVG Icons (B2B style, 20×20, 1.5px stroke) ──────────────────
function MicIcon({ className }: { className?: string }) {
  return (
    <svg className={className} width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
      <rect x="9" y="2" width="6" height="12" rx="3" />
      <path d="M5 10a7 7 0 0 0 14 0" />
      <line x1="12" y1="17" x2="12" y2="21" />
      <line x1="8" y1="21" x2="16" y2="21" />
    </svg>
  )
}

function MicOffIcon({ className }: { className?: string }) {
  return (
    <svg className={className} width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
      <rect x="9" y="2" width="6" height="12" rx="3" />
      <path d="M5 10a7 7 0 0 0 14 0" />
      <line x1="12" y1="17" x2="12" y2="21" />
      <line x1="8" y1="21" x2="16" y2="21" />
      <line x1="2" y1="2" x2="22" y2="22" />
    </svg>
  )
}

function SpeakerIcon({ className }: { className?: string }) {
  return (
    <svg className={className} width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
      <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
      <path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
      <path d="M19.07 4.93a10 10 0 0 1 0 14.14" />
    </svg>
  )
}

function SpeakerMuteIcon({ className }: { className?: string }) {
  return (
    <svg className={className} width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
      <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
      <line x1="23" y1="9" x2="17" y2="15" />
      <line x1="17" y1="9" x2="23" y2="15" />
    </svg>
  )
}

function AutoSpeakIcon({ active }: { active: boolean }) {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" style={{ opacity: active ? 1 : 0.4 }}>
      <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
      <path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
      {active && <circle cx="20" cy="6" r="3" fill="var(--accent)" stroke="none" />}
    </svg>
  )
}

// ── Locale → BCP-47 mapping ──────────────────────────────────────
const LOCALE_TO_BCP47: Record<string, string> = {
  en: 'en-US', vi: 'vi-VN', ja: 'ja-JP', ko: 'ko-KR',
  fr: 'fr-FR', zh: 'zh-CN', de: 'de-DE', es: 'es-ES',
  pt: 'pt-BR', th: 'th-TH', id: 'id-ID',
}
function toBcp47(locale: string): string {
  return LOCALE_TO_BCP47[locale] || locale
}

// ── Speech Recognition Hook ──────────────────────────────────────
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
        if (e.results[i].isFinal) {
          final += e.results[i][0].transcript
        } else {
          interim = e.results[i][0].transcript
        }
      }
      setTranscript(final + interim)
    }
    recognition.onerror = () => { setIsListening(false) }
    recognition.onend = () => { setIsListening(false) }
    recognitionRef.current = recognition
    recognition.start()
    setIsListening(true)
    setTranscript('')
  }, [isSupported])

  const stop = useCallback(() => {
    recognitionRef.current?.stop()
    setIsListening(false)
  }, [])

  const clear = useCallback(() => { setTranscript('') }, [])

  return { isListening, transcript, start, stop, clear, isSupported }
}

// ── Speech Synthesis helpers (TTS-1 via API + browser fallback) ──
const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
let currentAudio: HTMLAudioElement | null = null

// Default voice IDs per language (Google Cloud Neural2)
const DEFAULT_VOICES: Record<string, string> = {
  en: 'en-US-Neural2-F', vi: 'vi-VN-Neural2-A', ja: 'ja-JP-Neural2-B',
  ko: 'ko-KR-Neural2-A', zh: 'cmn-CN-Neural2-A', fr: 'fr-FR-Neural2-A',
  de: 'de-DE-Neural2-A', es: 'es-ES-Neural2-A', pt: 'pt-BR-Neural2-A',
  th: 'th-TH-Neural2-C', id: 'id-ID-Neural2-A', ms: 'ms-MY-Neural2-A',
}

function getVoiceForLang(bcp47: string): string {
  try {
    const locale = bcp47.split('-')[0] // "en-US" → "en"
    const settings = JSON.parse(localStorage.getItem('bpms_tts_voices') || '{}')
    return settings[locale] || DEFAULT_VOICES[locale] || 'en-US-Neural2-F'
  } catch { return 'en-US-Neural2-F' }
}

function cleanTextForSpeech(text: string): string {
  return tableToSpeech(text)
    .replace(/\*\*(.+?)\*\*/g, '$1')
    .replace(/`(.+?)`/g, '$1')
    .replace(/[-─]{3,}/g, '')
    .replace(/^(\d+)\.\s+/gm, 'Point $1, ')
    .replace(/^[-•]\s+/gm, ', ')
    .replace(/\(([^)]+)\)/g, ', $1, ')
    .replace(/\n{2,}/g, '. ')
    .replace(/\n/g, ', ')
    .trim()
}

async function speakText(text: string, lang = 'en-US') {
  stopSpeaking()
  const clean = cleanTextForSpeech(text)
  if (!clean) return

  // Try server-side TTS-1 first
  try {
    const resp = await fetch(`${API_URL}/ai/v1/audio/speech`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        model: 'tts-1',
        input: clean.slice(0, 4096),
        voice: getVoiceForLang(lang),
      }),
    })
    if (resp.ok && resp.headers.get('content-type')?.includes('audio')) {
      const blob = await resp.blob()
      const url = URL.createObjectURL(blob)
      const audio = new Audio(url)
      currentAudio = audio
      audio.onended = () => { URL.revokeObjectURL(url); currentAudio = null }
      audio.onerror = () => { URL.revokeObjectURL(url); currentAudio = null }
      audio.play()
      return
    }
  } catch {
    // API unavailable — fall through to browser TTS
  }

  // Fallback: browser SpeechSynthesis
  if ('speechSynthesis' in window) {
    window.speechSynthesis.cancel()
    const utt = new SpeechSynthesisUtterance(clean)
    utt.lang = lang
    utt.rate = 1.05
    utt.pitch = 1.0
    window.speechSynthesis.speak(utt)
  }
}

function tableToSpeech(text: string): string {
  const lines = text.split('\n')
  const result: string[] = []
  let headers: string[] = []
  let inTable = false
  let rowIndex = 0

  for (const line of lines) {
    const trimmed = line.trim()
    if (trimmed.startsWith('|') && trimmed.endsWith('|')) {
      const cells = trimmed.split('|').filter(Boolean).map(c => c.trim())
      if (cells.every(c => /^[-:]+$/.test(c))) continue
      if (!inTable) {
        inTable = true
        headers = cells
        rowIndex = 0
        continue
      }
      rowIndex++
      const parts = cells.map((val, i) => `${headers[i] || 'column ' + (i + 1)} is ${val}`)
      result.push(`Row ${rowIndex}: ${parts.join(', ')}`)
    } else {
      if (inTable) {
        inTable = false
        headers = []
        rowIndex = 0
      }
      result.push(line)
    }
  }
  return result.join('\n')
}

function stopSpeaking() {
  if (currentAudio) {
    currentAudio.pause()
    currentAudio.currentTime = 0
    currentAudio = null
  }
  if ('speechSynthesis' in window) window.speechSynthesis.cancel()
}

interface Props {
  isOpen: boolean
  onClose: () => void
}

export default function AIChatPanel({ isOpen, onClose }: Props) {
  const { t, locale } = useLocale()
  const navigate = useNavigate()
  const { messages, isLoading, sendMessage: rawSendMessage, clearSession, markRead,
    conversations, loadConversation, refreshConversations,
    deleteConversation, renameConversation } = useAIChat({
    onNavigate: (route: string) => navigate(route),
  })
  const mailThreadId = useMailThreadContext()
  const sendMessage = useCallback(
    (text: string) => {
      // When the user is viewing a mail thread, prepend a one-line context
      // hint so phrases like "summarize this" or "draft a reply" resolve to
      // the current thread without the user having to name it.
      const decorated = mailThreadId
        ? `[Context: you are currently viewing email thread ${mailThreadId}]\n${text}`
        : text
      rawSendMessage(decorated)
    },
    [mailThreadId, rawSendMessage],
  )
  const [input, setInput] = useState('')
  const [showHistory, setShowHistory] = useState(false)
  const [renamingId, setRenamingId] = useState<string | null>(null)
  const [renameValue, setRenameValue] = useState('')
  const renameInputRef = useRef<HTMLInputElement>(null)
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLTextAreaElement>(null)
  const [autoSpeak, setAutoSpeak] = useState(false)
  const [speakingId, setSpeakingId] = useState<string | null>(null)
  const prevMsgCountRef = useRef(0)
  const { isListening, transcript, start: startListening, stop: stopListening, clear: clearTranscript, isSupported: micSupported } = useSpeechRecognition()

  // Auto-scroll to bottom on new messages
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  // Focus input when panel opens, refresh history
  useEffect(() => {
    if (isOpen) {
      inputRef.current?.focus()
      markRead()
      refreshConversations()
    }
    setShowHistory(false)
  }, [isOpen, markRead, refreshConversations])

  // Handle incoming AI query from floating bar / command palette
  useEffect(() => {
    const handler = (e: Event) => {
      const msg = (e as CustomEvent).detail
      if (msg && typeof msg === 'string' && isOpen) {
        sendMessage(msg)
      }
    }
    window.addEventListener('bpms-ai-send', handler)
    return () => window.removeEventListener('bpms-ai-send', handler)
  }, [sendMessage, isOpen])

  // Sync voice transcript → input
  useEffect(() => {
    if (transcript) setInput(transcript)
  }, [transcript])

  // Auto-speak new assistant messages
  useEffect(() => {
    if (!autoSpeak || messages.length <= prevMsgCountRef.current) {
      prevMsgCountRef.current = messages.length
      return
    }
    const newMsgs = messages.slice(prevMsgCountRef.current)
    prevMsgCountRef.current = messages.length
    const lastAssistant = [...newMsgs].reverse().find(m => m.type === 'assistant')
    if (lastAssistant && lastAssistant.content) {
      setSpeakingId(lastAssistant.id)
      speakText(lastAssistant.content, toBcp47(locale)).then(() => {
        // Poll for completion (works for both Audio and SpeechSynthesis)
        const check = setInterval(() => {
          const audioPlaying = currentAudio && !currentAudio.paused
          const synthPlaying = 'speechSynthesis' in window && window.speechSynthesis.speaking
          if (!audioPlaying && !synthPlaying) { setSpeakingId(null); clearInterval(check) }
        }, 300)
      })
    }
  }, [messages, autoSpeak, locale])

  // Stop speech when panel closes
  useEffect(() => {
    if (!isOpen) { stopSpeaking(); setSpeakingId(null) }
  }, [isOpen])

  const handleSpeak = useCallback((msg: ChatMessage) => {
    if (speakingId === msg.id) {
      stopSpeaking()
      setSpeakingId(null)
    } else {
      setSpeakingId(msg.id)
      speakText(msg.content, toBcp47(locale)).then(() => {
        const check = setInterval(() => {
          const audioPlaying = currentAudio && !currentAudio.paused
          const synthPlaying = 'speechSynthesis' in window && window.speechSynthesis.speaking
          if (!audioPlaying && !synthPlaying) { setSpeakingId(null); clearInterval(check) }
        }, 300)
      })
    }
  }, [speakingId, locale])

  const handleMicToggle = useCallback(() => {
    if (isListening) {
      stopListening()
    } else {
      startListening(toBcp47(locale))
    }
  }, [isListening, startListening, stopListening, locale])

  // Keyboard shortcuts
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && isOpen) {
        onClose()
      }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [isOpen, onClose])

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

  // Build display messages with welcome
  const displayMessages: ChatMessage[] = messages.length === 0
    ? [{ id: 'welcome', type: 'welcome', content: t('ai_chat_welcome'), timestamp: 0 }]
    : messages

  return (
    <div className="ai-panel">
      <div className="ai-panel-header">
        <span className="ai-panel-title">{t('ai_chat')}</span>
        <div style={{ display: 'flex', gap: '4px' }}>
          <button
            className="ai-panel-btn"
            onClick={() => setShowHistory(!showHistory)}
            title="History"
            style={{ fontSize: '14px' }}
          >
            ☰
          </button>
          <button
            className="ai-panel-btn"
            onClick={() => { clearSession(); setShowHistory(false) }}
            title={t('ai_chat_new')}
          >
            +
          </button>
          <button
            className="ai-panel-btn"
            onClick={onClose}
            title="Close"
          >
            ✕
          </button>
        </div>
      </div>

      {showHistory && (
        <div className="ai-history-list">
          {conversations.length === 0 ? (
            <div style={{ padding: '12px', color: 'var(--text-light)', fontSize: '12px' }}>No conversations yet</div>
          ) : conversations.map(c => (
            <div key={c.id} className="ai-history-item">
              {renamingId === c.id ? (
                <form className="ai-history-rename" onSubmit={async (e) => {
                  e.preventDefault()
                  if (renameValue.trim()) {
                    await renameConversation(c.id, renameValue.trim())
                  }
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
                  onClick={(e) => {
                    e.stopPropagation()
                    setRenamingId(c.id)
                    setRenameValue(c.title || '')
                  }}
                >✎</button>
                <button
                  className="ai-history-action-btn ai-history-action-btn--danger"
                  title="Delete"
                  onClick={async (e) => {
                    e.stopPropagation()
                    await deleteConversation(c.id)
                  }}
                >✕</button>
              </div>
            </div>
          ))}
        </div>
      )}
      <div className="ai-panel-messages">
        {displayMessages.map(msg => (
          <AIChatMessage
            key={msg.id}
            message={msg}
            onSpeak={msg.type === 'assistant' || msg.type === 'welcome' ? () => handleSpeak(msg) : undefined}
            isSpeaking={speakingId === msg.id}
          />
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

      <div className="ai-panel-input">
        {speakingId ? (
          <div className="ai-speaking-bar">
            <SpeakerIcon />
            <div className="ai-speaking-wave">
              <span className="ai-wave-bar" />
              <span className="ai-wave-bar" />
              <span className="ai-wave-bar" />
              <span className="ai-wave-bar" />
              <span className="ai-wave-bar" />
            </div>
            <span className="ai-speaking-label">{t('ai_chat_speaking') || 'Speaking...'}</span>
            <button
              className="ai-speaking-stop"
              onClick={() => { stopSpeaking(); setSpeakingId(null) }}
              title="Stop"
              type="button"
            >
              <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" stroke="none">
                <rect x="6" y="6" width="12" height="12" rx="2" />
              </svg>
            </button>
          </div>
        ) : (
          <>
            <div className="ai-input-row">
              {micSupported && (
                <button
                  className={`ai-voice-btn ${isListening ? 'ai-voice-btn-active' : ''}`}
                  onClick={handleMicToggle}
                  title={isListening ? 'Stop listening' : 'Voice input'}
                  type="button"
                >
                  {isListening ? <MicOffIcon /> : <MicIcon />}
                  {isListening && <span className="ai-voice-pulse" />}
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
                className="ai-input-field"
              />
              <button
                className="ai-send-btn"
                onClick={handleSend}
                disabled={!input.trim() || isLoading}
              >
                {isLoading ? '...' : '→'}
              </button>
            </div>
            <div className="ai-input-toolbar">
              <button
                className={`ai-toolbar-btn ${autoSpeak ? 'ai-toolbar-btn-active' : ''}`}
                onClick={() => setAutoSpeak(!autoSpeak)}
                title={autoSpeak ? 'Auto-speak ON' : 'Auto-speak OFF'}
                type="button"
              >
                <AutoSpeakIcon active={autoSpeak} />
                <span>Auto-speak</span>
              </button>
            </div>
          </>
        )}
      </div>
    </div>
  )
}
