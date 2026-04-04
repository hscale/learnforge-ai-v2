import { useState, type FormEvent } from 'react'
import { useLocale } from '../hooks/useLocale'
import RelationPicker from './RelationPicker'
import type { RelationTarget } from './EditableCell'

interface Field {
  name: string
  label: string
  type?: string
  options?: string[]
  relationTarget?: RelationTarget
  isNullable?: boolean
}

interface Props {
  fields: Field[]
  values: Record<string, string>
  onSubmit: (values: Record<string, string>) => Promise<void> | void
  onCancel?: () => void
  submitLabel?: string
}

export default function RecordForm({ fields, values, onSubmit, onCancel, submitLabel }: Props) {
  const { t } = useLocale()
  const [form, setForm] = useState<Record<string, string>>(() => {
    const init: Record<string, string> = {}
    for (const f of fields) {
      init[f.name] = values[f.name] ?? ''
    }
    return init
  })
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const handleChange = (name: string, value: string) => {
    setForm(prev => ({ ...prev, [name]: value }))
  }

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setSubmitting(true)
    try {
      await onSubmit(form)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Operation failed'
      setError(msg)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form className="record-form" onSubmit={handleSubmit}>
      {error && <div className="error-msg">{error}</div>}
      {fields.map(f => {
        const nt = (f.type || 'TEXT').toUpperCase()
        return (
          <label key={f.name}>
            {f.label}
            {f.isNullable === false && <span className="required-mark"> *</span>}
            {renderFieldInput(f, nt, form[f.name] || '', handleChange)}
          </label>
        )
      })}
      <div className="form-actions">
        {onCancel && (
          <button type="button" className="btn btn-ghost" onClick={onCancel}>
            {t('cancel') || 'Cancel'}
          </button>
        )}
        <button type="submit" className="btn btn-primary" disabled={submitting}>
          {submitLabel || t('save') || 'Save'}
        </button>
      </div>
    </form>
  )
}

function renderFieldInput(
  f: Field,
  nt: string,
  value: string,
  onChange: (name: string, value: string) => void,
) {
  // RELATION → searchable picker
  if (nt === 'RELATION' && f.relationTarget) {
    return (
      <RelationPicker
        value={value}
        target={f.relationTarget}
        onSelect={(id) => onChange(f.name, id || '')}
        autoFocus={false}
      />
    )
  }

  // SELECT → dropdown
  if (nt === 'SELECT' && f.options && f.options.length > 0) {
    return (
      <select
        className="form-input"
        value={value}
        onChange={e => onChange(f.name, e.target.value)}
      >
        <option value="">—</option>
        {f.options.map(opt => <option key={opt} value={opt}>{opt}</option>)}
      </select>
    )
  }

  // BOOLEAN → toggle
  if (nt === 'BOOLEAN') {
    return (
      <div className="form-toggle-wrap">
        <button
          type="button"
          className={`form-toggle ${value === 'true' ? 'active' : ''}`}
          onClick={() => onChange(f.name, value === 'true' ? 'false' : 'true')}
        >
          <span className="form-toggle-knob" />
        </button>
        <span className="form-toggle-label">{value === 'true' ? 'Yes' : 'No'}</span>
      </div>
    )
  }

  // DATE_TIME / DATE → date input
  if (nt === 'DATE_TIME' || nt === 'DATE') {
    return (
      <input
        type="date"
        className="form-input"
        value={value ? value.split('T')[0] : ''}
        onChange={e => onChange(f.name, e.target.value)}
      />
    )
  }

  // NUMBER types
  if (['NUMBER', 'CURRENCY', 'PERCENT', 'INTEGER', 'RATING'].includes(nt)) {
    return (
      <input
        type="number"
        className="form-input"
        value={value}
        onChange={e => onChange(f.name, e.target.value)}
        step={nt === 'INTEGER' ? 1 : 'any'}
        placeholder={f.label}
      />
    )
  }

  // EMAIL
  if (nt === 'EMAIL') {
    return (
      <input
        type="email"
        className="form-input"
        value={value}
        onChange={e => onChange(f.name, e.target.value)}
        placeholder={f.label}
      />
    )
  }

  // LINK
  if (nt === 'LINK') {
    return (
      <input
        type="url"
        className="form-input"
        value={value}
        onChange={e => onChange(f.name, e.target.value)}
        placeholder="https://..."
      />
    )
  }

  // Default: text
  return (
    <input
      type="text"
      className="form-input"
      value={value}
      onChange={e => onChange(f.name, e.target.value)}
      placeholder={f.label}
    />
  )
}
