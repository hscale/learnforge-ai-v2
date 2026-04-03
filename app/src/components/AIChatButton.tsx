import { useState, useEffect, useCallback } from 'react'
import AIChatPanel from './AIChatPanel'

export default function AIChatButton() {
  const [isOpen, setIsOpen] = useState(false)

  const toggle = useCallback(() => setIsOpen(prev => !prev), [])
  const close = useCallback(() => setIsOpen(false), [])

  // Global keyboard shortcut: Cmd/Ctrl+Shift+A
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.shiftKey && e.key === 'a') {
        e.preventDefault()
        toggle()
      }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [toggle])

  return (
    <>
      <button
        className="ai-fab"
        onClick={toggle}
        aria-label="AI Assistant"
        title="AI Assistant (⌘⇧A)"
      >
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M12 3l1.5 4.5H18l-3.5 2.5L16 14.5 12 12l-4 2.5 1.5-4.5L6 7.5h4.5z" />
          <path d="M12 17v4" />
          <path d="M8 21h8" />
        </svg>
      </button>
      <AIChatPanel isOpen={isOpen} onClose={close} />
    </>
  )
}
