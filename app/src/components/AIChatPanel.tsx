import { useState, useRef, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAIChat } from '../hooks/useAIChat'
import { useLocale } from '../hooks/useLocale'
import AIChatMessage from './AIChatMessage'
import type { ChatMessage, ConversationSummary } from '../hooks/useAIChat'

interface Props {
  isOpen: boolean
  onClose: () => void
}

export default function AIChatPanel({ isOpen, onClose }: Props) {
  const { t } = useLocale()
  const navigate = useNavigate()
  const { messages, isLoading, sendMessage, clearSession, markRead,
    conversations, loadConversation, refreshConversations } = useAIChat({
    onNavigate: (route: string) => navigate(route),
  })
  const [input, setInput] = useState('')
  const [showHistory, setShowHistory] = useState(false)
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLTextAreaElement>(null)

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
    }
  }, [input, isLoading, sendMessage])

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

  if (!isOpen) return null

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
            <button
              key={c.id}
              className="ai-history-item"
              onClick={() => { loadConversation(c.id); setShowHistory(false) }}
            >
              <span className="ai-history-title">{c.title || 'Untitled'}</span>
              <span className="ai-history-meta">
                {c.messageCount} msgs · {new Date(c.updatedAt).toLocaleDateString()}
              </span>
            </button>
          ))}
        </div>
      )}
      <div className="ai-panel-messages">
        {displayMessages.map(msg => (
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

      <div className="ai-panel-input">
        <textarea
          ref={inputRef}
          value={input}
          onChange={e => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={t('ai_chat_placeholder')}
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
    </div>
  )
}
