import { useState } from 'react'
import { useLocale } from '../hooks/useLocale'
import {
  IconAlignLeft,
  IconHash,
  IconToggleLeft,
  IconCalendar,
  IconList,
  IconTags,
  IconStar,
  IconCurrencyDollar,
  IconMail,
  IconPhone,
  IconLink,
  IconNumbers,
  IconArrowsLeftRight,
  IconSearch,
} from '@tabler/icons-react'

interface FieldTypePickerProps {
  onSelect: (type: string) => void
  onCancel: () => void
}

const BASIC_TYPES = [
  { type: 'TEXT', label: 'Text', icon: IconAlignLeft },
  { type: 'NUMBER', label: 'Number', icon: IconHash },
  { type: 'BOOLEAN', label: 'Boolean', icon: IconToggleLeft },
  { type: 'DATE_TIME', label: 'Date', icon: IconCalendar },
  { type: 'SELECT', label: 'Select', icon: IconList },
  { type: 'MULTI_SELECT', label: 'Multi-select', icon: IconTags },
  { type: 'RATING', label: 'Rating', icon: IconStar },
  { type: 'CURRENCY', label: 'Currency', icon: IconCurrencyDollar },
  { type: 'EMAIL', label: 'Email', icon: IconMail },
  { type: 'PHONE', label: 'Phone', icon: IconPhone },
  { type: 'LINK', label: 'Link', icon: IconLink },
  { type: 'INTEGER', label: 'Integer', icon: IconNumbers },
]

const RELATION_TYPES = [
  { type: 'RELATION', label: 'Relation', icon: IconArrowsLeftRight },
]

export default function FieldTypePicker({ onSelect, onCancel }: FieldTypePickerProps) {
  const { t } = useLocale()
  const [search, setSearch] = useState('')

  const filterTypes = (types: typeof BASIC_TYPES) =>
    search
      ? types.filter(t => t.label.toLowerCase().includes(search.toLowerCase()))
      : types

  const filteredBasic = filterTypes(BASIC_TYPES)
  const filteredRelation = filterTypes(RELATION_TYPES)

  return (
    <div className="field-type-picker">
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
        <h3 style={{ margin: 0, fontSize: 18, fontWeight: 600 }}>{t('select_field_type')}</h3>
        <button className="btn btn-ghost" style={{ fontSize: 12, padding: '4px 10px' }} onClick={onCancel}>{t('cancel')}</button>
      </div>

      <div style={{ position: 'relative', marginBottom: 20 }}>
        <IconSearch size={14} stroke={1.5} style={{ position: 'absolute', left: 10, top: 10, color: 'var(--text-light)' }} />
        <input
          type="text"
          style={{ width: '100%', paddingLeft: 30, padding: '8px 12px 8px 30px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 13, outline: 'none' }}
          placeholder={t('search_type')}
          value={search}
          onChange={e => setSearch(e.target.value)}
          autoFocus
        />
      </div>

      {filteredBasic.length > 0 && (
        <>
          <div style={{ fontSize: 11, fontWeight: 500, textTransform: 'uppercase', letterSpacing: 0.5, color: 'var(--text-light)', marginBottom: 8 }}>{t('basic_types')}</div>
          <div className="field-type-grid">
            {filteredBasic.map(ft => (
              <button key={ft.type} className="field-type-card" onClick={() => onSelect(ft.type)}>
                <ft.icon size={18} stroke={1.5} />
                <span>{ft.label}</span>
              </button>
            ))}
          </div>
        </>
      )}

      {filteredRelation.length > 0 && (
        <>
          <div style={{ fontSize: 11, fontWeight: 500, textTransform: 'uppercase', letterSpacing: 0.5, color: 'var(--text-light)', marginBottom: 8, marginTop: 20 }}>{t('relation_types')}</div>
          <div className="field-type-grid">
            {filteredRelation.map(ft => (
              <button key={ft.type} className="field-type-card" onClick={() => onSelect(ft.type)}>
                <ft.icon size={18} stroke={1.5} />
                <span>{ft.label}</span>
              </button>
            ))}
          </div>
        </>
      )}

      {filteredBasic.length === 0 && filteredRelation.length === 0 && (
        <div style={{ textAlign: 'center', color: 'var(--text-light)', padding: 24, fontSize: 13 }}>{t('no_types_match')}</div>
      )}
    </div>
  )
}
