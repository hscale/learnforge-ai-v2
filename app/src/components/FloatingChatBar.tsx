import { useState, useRef, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'

interface Props {
  onSend: (message: string) => void
}

export default function FloatingChatBar({ onSend }: Props) {
  const { t } = useLocale()
  const [input, setInput] = useState('')
  const inputRef = useRef<HTMLInputElement>(null)

  const handleSend = useCallback(() => {
    if (input.trim()) {
      onSend(input.trim())
      setInput('')
    }
  }, [input, onSend])

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  return (
    <div className="floating-chat-bar">
      <div className="floating-chat-bar-inner">
        <svg className="floating-chat-bar-icon" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
          <rect x="3" y="4" width="18" height="12" rx="3" />
          <circle cx="9" cy="10" r="1.5" fill="currentColor" stroke="none" />
          <circle cx="15" cy="10" r="1.5" fill="currentColor" stroke="none" />
          <path d="M9 20l3-4 3 4" />
        </svg>
        <input
          ref={inputRef}
          type="text"
          value={input}
          onChange={e => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={t('floating_chat_placeholder')}
          className="floating-chat-bar-input"
        />
        <button
          className="floating-chat-bar-send"
          onClick={handleSend}
          disabled={!input.trim()}
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <line x1="22" y1="2" x2="11" y2="13" />
            <polygon points="22 2 15 22 11 13 2 9 22 2" />
          </svg>
        </button>
        <kbd className="floating-chat-bar-kbd">
          {navigator.platform?.includes('Mac') ? '\u2318\u21E7A' : 'Ctrl⇧A'}
        </kbd>
      </div>
    </div>
  )
}
