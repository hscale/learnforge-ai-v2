import { useState, useRef, useEffect } from 'react'
import { IconPencil } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

export type FieldType = 'TEXT' | 'EMAIL' | 'PHONE' | 'LINK' | 'NUMBER' | 'CURRENCY' | 'PERCENT' | 'RATING' | 'INTEGER' |
  'BOOLEAN' | 'DATE_TIME' | 'DATE' | 'SELECT' | 'MULTI_SELECT' | 'UUID' | 'RELATION' | 'JSON' | string

interface EditableCellProps {
  value: unknown
  fieldType?: FieldType
  fieldName?: string
  options?: string[] // for SELECT fields
  onSave: (newValue: unknown) => void
  forceEdit?: boolean // for inline add row
  onEditDone?: () => void // callback when editing finishes (for inline add)
}

export default function EditableCell({ value, fieldType = 'TEXT', fieldName, options, onSave, forceEdit, onEditDone }: EditableCellProps) {
  const { t } = useLocale()
  const [editing, setEditing] = useState(false)
  const [editValue, setEditValue] = useState('')
  const inputRef = useRef<HTMLInputElement | HTMLSelectElement>(null)
  const clickTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  // Support forceEdit for inline add rows
  useEffect(() => {
    if (forceEdit && !editing) {
      setEditValue(strValue)
      setEditing(true)
    }
  }, [forceEdit])

  const strValue = value === null || value === undefined ? '' :
    typeof value === 'object' ? JSON.stringify(value) : String(value)

  useEffect(() => {
    if (editing && inputRef.current) {
      inputRef.current.focus()
      if (inputRef.current instanceof HTMLInputElement) inputRef.current.select()
    }
  }, [editing])

  // Pencil icon click — enters edit mode for this cell
  const startEdit = (e: React.MouseEvent) => {
    e.stopPropagation()
    if (normType(fieldType) === 'BOOLEAN') {
      onSave(value === true || value === 'true' ? false : true)
      return
    }
    setEditValue(strValue)
    setEditing(true)
  }

  // Clean up timer on unmount
  useEffect(() => {
    return () => {
      if (clickTimerRef.current) clearTimeout(clickTimerRef.current)
    }
  }, [])

  const save = () => {
    setEditing(false)
    if (editValue !== strValue) {
      const coerced = coerceValue(editValue, fieldType)
      onSave(coerced)
    }
    onEditDone?.()
  }

  const cancel = () => {
    setEditing(false)
    onEditDone?.()
  }

  // ── Editing state ──
  if (editing) {
    const nt = normType(fieldType)

    // SELECT -> dropdown
    if (nt === 'SELECT' && options && options.length > 0) {
      return (
        <select
          ref={inputRef as React.RefObject<HTMLSelectElement>}
          className="cell-input"
          value={editValue}
          onChange={e => { setEditValue(e.target.value); }}
          onBlur={save}
          onClick={e => e.stopPropagation()}
        >
          <option value="">—</option>
          {options.map(opt => <option key={opt} value={opt}>{opt}</option>)}
        </select>
      )
    }

    // DATE_TIME -> date input
    if (nt === 'DATE_TIME' || nt === 'DATE') {
      const dateVal = editValue ? editValue.split('T')[0] : ''
      return (
        <input
          ref={inputRef as React.RefObject<HTMLInputElement>}
          type="date"
          className="cell-input"
          value={dateVal}
          onChange={e => setEditValue(e.target.value)}
          onBlur={save}
          onKeyDown={e => { if (e.key === 'Enter') save(); if (e.key === 'Escape') cancel() }}
          onClick={e => e.stopPropagation()}
        />
      )
    }

    // NUMBER / CURRENCY / PERCENT / INTEGER / RATING -> number input
    if (['NUMBER', 'CURRENCY', 'PERCENT', 'INTEGER', 'RATING'].includes(nt)) {
      return (
        <input
          ref={inputRef as React.RefObject<HTMLInputElement>}
          type="number"
          className="cell-input"
          value={editValue}
          onChange={e => setEditValue(e.target.value)}
          onBlur={save}
          onKeyDown={e => { if (e.key === 'Enter') save(); if (e.key === 'Escape') cancel() }}
          onClick={e => e.stopPropagation()}
          step={nt === 'INTEGER' ? 1 : 'any'}
        />
      )
    }

    // Default: text input (EMAIL, PHONE, LINK, TEXT, etc.)
    return (
      <input
        ref={inputRef as React.RefObject<HTMLInputElement>}
        type={nt === 'EMAIL' ? 'email' : nt === 'LINK' ? 'url' : 'text'}
        className="cell-input"
        value={editValue}
        onChange={e => setEditValue(e.target.value)}
        onBlur={save}
        onKeyDown={e => { if (e.key === 'Enter') save(); if (e.key === 'Escape') cancel() }}
        onClick={e => e.stopPropagation()}
      />
    )
  }

  // ── Display state (type-aware rendering) ──
  const nt = normType(fieldType)
  const empty = value === null || value === undefined || strValue === ''

  // Pencil icon shown on cell hover — clicking it enters edit mode
  const pencilIcon = !forceEdit ? (
    <span className="cell-edit-icon" onClick={startEdit} title={t('click_to_edit')}>
      <IconPencil size={12} stroke={1.5} />
    </span>
  ) : null

  // Boolean -> checkbox toggle (pencil icon clicks toggle)
  if (nt === 'BOOLEAN') {
    const checked = value === true || value === 'true'
    return (
      <span className="cell-display cell-bool">
        <span className={`cell-checkbox ${checked ? 'checked' : ''}`}>
          {checked ? '\u2713' : ''}
        </span>
        <span style={{ color: 'var(--text-light)', fontSize: 12 }}>{checked ? t('true_label') : t('false_label')}</span>
        {pencilIcon}
      </span>
    )
  }

  // SELECT -> colored tag
  if (nt === 'SELECT' && !empty) {
    const tc = tagColor(strValue)
    return (
      <span className="cell-display">
        <span className="cell-tag" style={{ background: tc.bg, color: tc.text }}>
          {strValue}
        </span>
        {pencilIcon}
      </span>
    )
  }

  // EMAIL -> clickable link
  if (nt === 'EMAIL' && !empty) {
    return (
      <span className="cell-display">
        <a href={`mailto:${strValue}`} className="cell-link" onClick={e => e.stopPropagation()}>{strValue}</a>
        {pencilIcon}
      </span>
    )
  }

  // LINK -> clickable URL or avatar thumbnail
  if (nt === 'LINK' && !empty) {
    const isImage = /\.(jpg|jpeg|png|gif|webp|svg)(\?|$)/i.test(strValue) ||
      (fieldName && /avatar|image|photo|logo|picture/i.test(fieldName))
    if (isImage) {
      return (
        <span className="cell-display cell-avatar">
          <img src={strValue.startsWith('http') ? strValue : `https://${strValue}`} alt="" className="cell-avatar-img" onError={e => { (e.target as HTMLImageElement).style.display = 'none' }} />
          {pencilIcon}
        </span>
      )
    }
    return (
      <span className="cell-display">
        <a href={strValue.startsWith('http') ? strValue : `https://${strValue}`} target="_blank" rel="noopener noreferrer" className="cell-link" onClick={e => e.stopPropagation()}>{strValue}</a>
        {pencilIcon}
      </span>
    )
  }

  // CURRENCY -> formatted with $
  if (nt === 'CURRENCY' && !empty) {
    const num = parseFloat(strValue)
    return (
      <span className="cell-display cell-number">
        ${isNaN(num) ? strValue : num.toLocaleString()}
        {pencilIcon}
      </span>
    )
  }

  // PERCENT -> with %
  if (nt === 'PERCENT' && !empty) {
    return (
      <span className="cell-display cell-number">
        {strValue}%
        {pencilIcon}
      </span>
    )
  }

  // NUMBER / INTEGER / RATING -> right-aligned
  if (['NUMBER', 'INTEGER', 'RATING'].includes(nt) && !empty) {
    return (
      <span className="cell-display cell-number">
        {strValue}
        {pencilIcon}
      </span>
    )
  }

  // DATE_TIME -> formatted date
  if ((nt === 'DATE_TIME' || nt === 'DATE') && !empty) {
    const d = new Date(strValue)
    const formatted = isNaN(d.getTime()) ? strValue : d.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
    return (
      <span className="cell-display">
        {formatted}
        {pencilIcon}
      </span>
    )
  }

  // RELATION (UUID) -> show link icon + truncated ID
  if ((nt === 'RELATION' || nt === 'UUID') && !empty) {
    const isRelationId = fieldName && /Id$/.test(fieldName)
    return (
      <span className="cell-display cell-relation-id">
        {isRelationId ? (
          <><span className="cell-relation-icon" title={strValue}>&#x1F517;</span>{strValue.slice(0, 6)}</>
        ) : (
          strValue.length > 8 ? strValue.slice(0, 8) + '\u2026' : strValue
        )}
        {pencilIcon}
      </span>
    )
  }

  // RELATION (UUID) empty -> dash
  if ((nt === 'RELATION' || nt === 'UUID') && empty) {
    return (
      <span className="cell-display cell-relation-id">
        <span style={{ color: 'var(--border)' }}>&mdash;</span>
        {pencilIcon}
      </span>
    )
  }

  // Default text
  return (
    <span className="cell-display">
      {empty ? <span style={{ color: 'var(--border)' }}>&mdash;</span> : strValue}
      {pencilIcon}
    </span>
  )
}

// ── Helpers ──

function normType(t: string): string {
  return t.toUpperCase()
}

function coerceValue(val: string, fieldType: string): unknown {
  const nt = normType(fieldType)
  if (val === '') return null
  if (['NUMBER', 'CURRENCY', 'PERCENT', 'RATING'].includes(nt)) return parseFloat(val)
  if (nt === 'INTEGER') return parseInt(val, 10)
  if (nt === 'BOOLEAN') return val === 'true'
  return val
}

// Simple deterministic color for SELECT tags — uses CSS variables for theme support
function tagColor(val: string): { bg: string; text: string } {
  const palette = [
    { bg: 'var(--warning-bg)', text: 'var(--warning-text)' },
    { bg: 'var(--info-bg)', text: 'var(--info-text)' },
    { bg: 'var(--success-bg)', text: 'var(--success-text)' },
    { bg: 'var(--purple-bg)', text: 'var(--purple-text)' },
    { bg: 'var(--error-bg)', text: 'var(--error-text)' },
    { bg: 'var(--neutral-bg)', text: 'var(--neutral-text)' },
  ]
  let hash = 0
  for (let i = 0; i < val.length; i++) hash = val.charCodeAt(i) + ((hash << 5) - hash)
  return palette[Math.abs(hash) % palette.length]
}
