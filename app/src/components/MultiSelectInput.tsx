import { useState, useRef, useEffect } from 'react'

interface MultiSelectInputProps {
  value: string[] // array of selected values
  options: string[]
  onChange: (values: string[]) => void
  placeholder?: string
}

export default function MultiSelectInput({ value, options, onChange, placeholder }: MultiSelectInputProps) {
  const [open, setOpen] = useState(false)
  const [search, setSearch] = useState('')
  const wrapRef = useRef<HTMLDivElement>(null)

  // Close dropdown on outside click
  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) setOpen(false)
    }
    document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [])

  const filtered = options.filter(
    opt => !value.includes(opt) && opt.toLowerCase().includes(search.toLowerCase())
  )

  const addValue = (opt: string) => {
    onChange([...value, opt])
    setSearch('')
  }

  const removeValue = (opt: string) => {
    onChange(value.filter(v => v !== opt))
  }

  return (
    <div className="multi-select" ref={wrapRef} onClick={e => e.stopPropagation()}>
      <div className="multi-select-chips" onClick={() => setOpen(true)}>
        {value.map(v => (
          <span key={v} className="multi-select-chip">
            {v}
            <button
              type="button"
              className="multi-select-chip-remove"
              onClick={e => { e.stopPropagation(); removeValue(v) }}
            >&times;</button>
          </span>
        ))}
        <input
          className="multi-select-input"
          value={search}
          onChange={e => { setSearch(e.target.value); setOpen(true) }}
          onFocus={() => setOpen(true)}
          placeholder={value.length === 0 ? (placeholder || 'Select...') : ''}
        />
      </div>
      {open && filtered.length > 0 && (
        <div className="multi-select-dropdown">
          {filtered.map(opt => (
            <div
              key={opt}
              className="multi-select-option"
              onMouseDown={() => addValue(opt)}
            >
              {opt}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
