import { useState, useRef, useEffect } from 'react'
import { IconPencil, IconStar, IconStarFilled } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'
import RelationPicker, { getCachedName, resolveRelationName } from './RelationPicker'
import MultiSelectInput from './MultiSelectInput'

export type FieldType = 'TEXT' | 'EMAIL' | 'PHONE' | 'LINK' | 'NUMBER' | 'CURRENCY' | 'PERCENT' | 'RATING' | 'INTEGER' |
  'BOOLEAN' | 'DATE_TIME' | 'DATE' | 'SELECT' | 'MULTI_SELECT' | 'UUID' | 'RELATION' | 'JSON' | string

export interface RelationTarget {
  singular: string
  plural: string
  labelField: string
}

interface EditableCellProps {
  value: unknown
  fieldType?: FieldType
  fieldName?: string
  options?: string[] // for SELECT fields
  relationTarget?: RelationTarget // for RELATION fields
  onSave: (newValue: unknown) => void
  forceEdit?: boolean // for inline add row
  onEditDone?: () => void // callback when editing finishes (for inline add)
}

export default function EditableCell({ value, fieldType = 'TEXT', fieldName, options, relationTarget, onSave, forceEdit, onEditDone }: EditableCellProps) {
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

    // MULTI_SELECT -> chip input
    if (nt === 'MULTI_SELECT' && options && options.length > 0) {
      const currentValues = parseMultiSelectValue(editValue)
      return (
        <MultiSelectInput
          value={currentValues}
          options={options}
          onChange={(vals) => {
            const json = JSON.stringify(vals)
            setEditValue(json)
            onSave(vals)
            setEditing(false)
            onEditDone?.()
          }}
        />
      )
    }

    // RATING -> star picker
    if (nt === 'RATING') {
      const current = parseInt(editValue) || 0
      return (
        <span className="cell-rating-edit" onClick={e => e.stopPropagation()}>
          {[1, 2, 3, 4, 5].map(star => (
            <span
              key={star}
              className="cell-rating-star"
              onClick={() => {
                const newVal = star === current ? 0 : star
                onSave(newVal)
                setEditing(false)
                onEditDone?.()
              }}
            >
              {star <= current
                ? <IconStarFilled size={16} />
                : <IconStar size={16} stroke={1.5} />
              }
            </span>
          ))}
        </span>
      )
    }

    // RELATION -> searchable picker
    if (nt === 'RELATION' && relationTarget) {
      return (
        <RelationPicker
          value={strValue}
          target={relationTarget}
          onSelect={(id) => {
            onSave(id)
            setEditing(false)
            onEditDone?.()
          }}
          onClose={() => { setEditing(false); onEditDone?.() }}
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

  // CURRENCY -> locale-aware formatting
  if (nt === 'CURRENCY' && !empty) {
    const num = parseFloat(strValue)
    const formatted = isNaN(num) ? strValue : currencyFormatter.format(num)
    return (
      <span className="cell-display cell-number">
        {formatted}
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

  // RATING -> star display
  if (nt === 'RATING' && !empty) {
    const rating = parseInt(strValue) || 0
    return (
      <span className="cell-display cell-rating">
        {[1, 2, 3, 4, 5].map(star => (
          <span key={star} className="cell-rating-star-display">
            {star <= rating
              ? <IconStarFilled size={14} style={{ color: 'var(--warning-text)' }} />
              : <IconStar size={14} stroke={1.5} style={{ color: 'var(--border)' }} />
            }
          </span>
        ))}
        {pencilIcon}
      </span>
    )
  }

  // MULTI_SELECT -> colored chips
  if (nt === 'MULTI_SELECT' && !empty) {
    const values = parseMultiSelectValue(strValue)
    return (
      <span className="cell-display">
        {values.map(v => {
          const tc = tagColor(v)
          return <span key={v} className="cell-tag" style={{ background: tc.bg, color: tc.text, marginRight: 4 }}>{v}</span>
        })}
        {pencilIcon}
      </span>
    )
  }

  // NUMBER / INTEGER -> right-aligned
  if (['NUMBER', 'INTEGER'].includes(nt) && !empty) {
    return (
      <span className="cell-display cell-number">
        {strValue}
        {pencilIcon}
      </span>
    )
  }

  // DATE_TIME -> locale-aware formatted date
  if ((nt === 'DATE_TIME' || nt === 'DATE') && !empty) {
    const d = new Date(strValue)
    const formatted = isNaN(d.getTime()) ? strValue : d.toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' })
    return (
      <span className="cell-display">
        {formatted}
        {pencilIcon}
      </span>
    )
  }

  // RELATION -> show resolved name or UUID fallback
  if ((nt === 'RELATION' || nt === 'UUID') && !empty) {
    return (
      <span className="cell-display cell-relation-id">
        <RelationDisplayName
          id={strValue}
          target={relationTarget}
          singular={fieldName?.replace(/Id$/, '') || ''}
        />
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

// ── Relation display name resolver ──

function RelationDisplayName({ id, target }: { id: string; target?: RelationTarget; singular: string }) {
  const targetSingular = target?.singular
  const [name, setName] = useState('')

  useEffect(() => {
    if (!target || !targetSingular) return
    // Check cache first
    const cached = getCachedName(targetSingular, id)
    if (cached) { setName(cached); return }
    // Resolve async
    let cancelled = false
    resolveRelationName(target, id).then(n => {
      if (!cancelled) setName(n)
    })
    return () => { cancelled = true }
  }, [id, targetSingular])  // targetSingular: undefined → "company" triggers re-run

  if (name) {
    return <span className="cell-relation-name" title={id}>{name}</span>
  }
  return (
    <><span className="cell-relation-icon" title={id}>&#x1F517;</span>{id.slice(0, 8)}&hellip;</>
  )
}

// ── Helpers ──

const currencyFormatter = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', minimumFractionDigits: 0 })

function parseMultiSelectValue(raw: unknown): string[] {
  try {
    const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
    return Array.isArray(parsed) ? parsed : []
  } catch {
    const str = String(raw || '')
    return str ? str.split(',').map(s => s.trim()).filter(Boolean) : []
  }
}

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
