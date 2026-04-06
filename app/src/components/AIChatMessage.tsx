import type { ChatMessage } from '../hooks/useAIChat'
import { useLocale } from '../hooks/useLocale'

function SpeakerIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
      <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
      <path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
      <path d="M19.07 4.93a10 10 0 0 1 0 14.14" />
    </svg>
  )
}

function StopSpeakIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
      <rect x="6" y="6" width="12" height="12" rx="2" />
    </svg>
  )
}

interface Props {
  message: ChatMessage
  onSpeak?: () => void
  isSpeaking?: boolean
}

export default function AIChatMessage({ message, onSpeak, isSpeaking }: Props) {
  const { t } = useLocale()

  if (message.type === 'user') {
    return (
      <div className="ai-msg ai-msg-user">
        <div className="ai-msg-bubble ai-msg-bubble-user">{message.content}</div>
      </div>
    )
  }

  if (message.type === 'assistant') {
    return (
      <div className="ai-msg ai-msg-assistant">
        <div className="ai-msg-bubble ai-msg-bubble-assistant">
          <MarkdownContent content={message.content} />
          {onSpeak && (
            <button
              className={`ai-speak-btn ${isSpeaking ? 'ai-speak-btn-active' : ''}`}
              onClick={onSpeak}
              title={isSpeaking ? 'Stop speaking' : 'Read aloud'}
              type="button"
            >
              {isSpeaking ? <StopSpeakIcon /> : <SpeakerIcon />}
            </button>
          )}
        </div>
      </div>
    )
  }

  if (message.type === 'tool_start') {
    return (
      <div className="ai-msg ai-msg-tool">
        <div className="ai-tool-card ai-tool-running">
          <span className="ai-tool-icon">⚙</span>
          <span className="ai-tool-name">{formatToolName(message.tool || '')}</span>
          <span className="ai-tool-status">{t('ai_chat_tool_running')}...</span>
        </div>
      </div>
    )
  }

  if (message.type === 'tool_result') {
    const success = message.toolSuccess
    return (
      <div className="ai-msg ai-msg-tool">
        <div className={`ai-tool-card ${success ? 'ai-tool-done' : 'ai-tool-failed'}`}>
          <span className="ai-tool-icon">{success ? '✓' : '✗'}</span>
          <span className="ai-tool-name">{formatToolName(message.tool || '')}</span>
          <span className="ai-tool-status">
            {success ? t('ai_chat_tool_done') : t('ai_chat_tool_failed')}
          </span>
        </div>
        {success && message.toolResult && (
          <ToolResultDisplay result={message.toolResult} tool={message.tool || ''} />
        )}
      </div>
    )
  }

  if (message.type === 'error') {
    return (
      <div className="ai-msg ai-msg-error">
        <div className="ai-msg-bubble ai-msg-bubble-error">{message.content}</div>
      </div>
    )
  }

  if (message.type === 'welcome') {
    return (
      <div className="ai-msg ai-msg-assistant">
        <div className="ai-msg-bubble ai-msg-bubble-assistant">
          {message.content}
          {onSpeak && (
            <button
              className={`ai-speak-btn ${isSpeaking ? 'ai-speak-btn-active' : ''}`}
              onClick={onSpeak}
              title={isSpeaking ? 'Stop speaking' : 'Read aloud'}
              type="button"
            >
              {isSpeaking ? <StopSpeakIcon /> : <SpeakerIcon />}
            </button>
          )}
        </div>
      </div>
    )
  }

  return null
}

function MarkdownContent({ content }: { content: string }) {
  // Simple markdown: bold, inline code, tables
  const lines = content.split('\n')
  const elements: JSX.Element[] = []
  let tableLines: string[] = []
  let inTable = false

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]

    if (line.trim().startsWith('|') && line.trim().endsWith('|')) {
      if (!inTable) inTable = true
      tableLines.push(line)
      continue
    }

    if (inTable) {
      elements.push(<SimpleTable key={`table-${i}`} lines={tableLines} />)
      tableLines = []
      inTable = false
    }

    if (line.trim() === '') {
      elements.push(<br key={`br-${i}`} />)
    } else {
      elements.push(<p key={`p-${i}`} style={{ margin: '2px 0' }} dangerouslySetInnerHTML={{
        __html: line
          .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
          .replace(/`(.+?)`/g, '<code style="background:var(--bg-input);padding:1px 4px;border-radius:3px;font-size:12px">$1</code>')
      }} />)
    }
  }

  if (inTable && tableLines.length > 0) {
    elements.push(<SimpleTable key="table-end" lines={tableLines} />)
  }

  return <>{elements}</>
}

function SimpleTable({ lines }: { lines: string[] }) {
  const rows = lines
    .filter(l => !l.match(/^\|[\s-|]+\|$/)) // skip separator rows
    .map(l => l.split('|').filter(Boolean).map(c => c.trim()))

  if (rows.length === 0) return null

  const header = rows[0]
  const body = rows.slice(1)

  return (
    <div style={{ overflowX: 'auto', margin: '4px 0' }}>
      <table className="ai-table">
        <thead>
          <tr>{header.map((h, i) => <th key={i}>{h}</th>)}</tr>
        </thead>
        <tbody>
          {body.map((row, ri) => (
            <tr key={ri}>{row.map((cell, ci) => <td key={ci}>{cell}</td>)}</tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function ToolResultDisplay({ result, tool }: { result: any; tool: string }) {
  if (!result) return null

  // Parse if string
  let data = result
  if (typeof result === 'string') {
    try { data = JSON.parse(result) } catch { return null }
  }

  // Query results with records
  if (data.records && Array.isArray(data.records) && data.records.length > 0) {
    const records = data.records.slice(0, 10) // show max 10
    const keys = Object.keys(records[0]).filter(k => k !== 'id' && k !== 'deletedAt')
    return (
      <div style={{ overflowX: 'auto', margin: '4px 0' }}>
        <table className="ai-table">
          <thead>
            <tr>{keys.map(k => <th key={k}>{k}</th>)}</tr>
          </thead>
          <tbody>
            {records.map((r: any, i: number) => (
              <tr key={i}>{keys.map(k => <td key={k}>{formatValue(r[k])}</td>)}</tr>
            ))}
          </tbody>
        </table>
        {data.total_count > records.length && (
          <div style={{ fontSize: '11px', color: 'var(--text-light)', marginTop: '2px' }}>
            Showing {records.length} of {data.total_count}
          </div>
        )}
      </div>
    )
  }

  // Aggregation result
  if (data.aggregation && data.value !== undefined) {
    return (
      <div className="ai-agg-result">
        <span className="ai-agg-label">{data.aggregation}({data.field || '*'})</span>
        <span className="ai-agg-value">{formatValue(data.value)}</span>
      </div>
    )
  }

  // Created objects
  if (data.created_objects) {
    return (
      <div className="ai-created-list">
        {data.created_objects.map((obj: any, i: number) => (
          <div key={i} className="ai-created-item">
            ✓ {obj.label} — {obj.field_count} fields
          </div>
        ))}
      </div>
    )
  }

  return null
}

function formatToolName(name: string): string {
  return name.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())
}

function formatValue(v: any): string {
  if (v === null || v === undefined) return '—'
  if (typeof v === 'boolean') return v ? 'Yes' : 'No'
  if (typeof v === 'object') return JSON.stringify(v)
  return String(v)
}
