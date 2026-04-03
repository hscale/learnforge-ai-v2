import { useState, type FormEvent } from 'react'

interface Field {
  name: string
  label: string
}

interface Props {
  fields: Field[]
  values: Record<string, string>
  onSubmit: (values: Record<string, string>) => Promise<void> | void
  onCancel?: () => void
  submitLabel?: string
}

export default function RecordForm({ fields, values, onSubmit, onCancel, submitLabel = 'Save' }: Props) {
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
      {fields.map(f => (
        <label key={f.name}>
          {f.label}
          <input
            type="text"
            value={form[f.name] || ''}
            onChange={e => handleChange(f.name, e.target.value)}
            placeholder={f.label}
          />
        </label>
      ))}
      <div className="form-actions">
        {onCancel && (
          <button type="button" className="btn btn-ghost" onClick={onCancel}>
            Cancel
          </button>
        )}
        {submitLabel && (
          <button type="submit" className="btn btn-primary" disabled={submitting}>
            {submitLabel}
          </button>
        )}
      </div>
    </form>
  )
}
