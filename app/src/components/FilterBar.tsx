import { useState, useRef, useEffect } from 'react'
import { IconFilter, IconArrowsSort, IconX } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

export interface FilterCondition {
  field: string
  operator: string
  value: string
}

export interface SortCondition {
  field: string
  direction: 'AscNullsLast' | 'DescNullsLast'
}

interface Props {
  columns: string[]
  filters: FilterCondition[]
  sort: SortCondition | null
  onFiltersChange: (filters: FilterCondition[]) => void
  onSortChange: (sort: SortCondition | null) => void
}

const OPERATOR_KEYS: { value: string; key: string }[] = [
  { value: 'eq', key: 'op_equals' },
  { value: 'neq', key: 'op_not_equals' },
  { value: 'like', key: 'op_contains' },
  { value: 'gt', key: 'op_greater' },
  { value: 'lt', key: 'op_less' },
  { value: 'gte', key: 'op_gte' },
  { value: 'lte', key: 'op_lte' },
]

function snakeToLabel(s: string): string {
  return s.split('_').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ')
}

export default function FilterBar({ columns, filters, sort, onFiltersChange, onSortChange }: Props) {
  const { t } = useLocale()

  const OPERATORS = OPERATOR_KEYS.map(o => ({ value: o.value, label: t(o.key) }))
  const [showFilterMenu, setShowFilterMenu] = useState(false)
  const [showSortMenu, setShowSortMenu] = useState(false)
  const filterRef = useRef<HTMLDivElement>(null)
  const sortRef = useRef<HTMLDivElement>(null)

  // Draft filter state
  const [draftField, setDraftField] = useState(columns[0] || '')
  const [draftOp, setDraftOp] = useState('eq')
  const [draftValue, setDraftValue] = useState('')

  useEffect(() => {
    if (columns.length > 0 && !draftField) setDraftField(columns[0])
  }, [columns, draftField])

  // Close menus on outside click
  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (filterRef.current && !filterRef.current.contains(e.target as Node)) setShowFilterMenu(false)
      if (sortRef.current && !sortRef.current.contains(e.target as Node)) setShowSortMenu(false)
    }
    document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [])

  const addFilter = () => {
    if (!draftField || !draftValue.trim()) return
    onFiltersChange([...filters, { field: draftField, operator: draftOp, value: draftValue.trim() }])
    setDraftValue('')
    setShowFilterMenu(false)
  }

  const removeFilter = (idx: number) => {
    onFiltersChange(filters.filter((_, i) => i !== idx))
  }

  const setSort = (field: string, direction: 'AscNullsLast' | 'DescNullsLast') => {
    onSortChange({ field, direction })
    setShowSortMenu(false)
  }

  return (
    <div className="filter-bar">
      <div className="filter-bar-controls">
        <div className="filter-dropdown" ref={filterRef}>
          <button className="btn btn-ghost btn-sm" onClick={() => setShowFilterMenu(!showFilterMenu)}>
            <IconFilter size={15} stroke={1.5} /> {t('filter')}
          </button>
          {showFilterMenu && (
            <div className="dropdown-menu filter-menu">
              <div className="filter-menu-row">
                <select value={draftField} onChange={e => setDraftField(e.target.value)}>
                  {columns.map(c => <option key={c} value={c}>{snakeToLabel(c)}</option>)}
                </select>
                <select value={draftOp} onChange={e => setDraftOp(e.target.value)}>
                  {OPERATORS.map(o => <option key={o.value} value={o.value}>{o.label}</option>)}
                </select>
                <input
                  type="text"
                  placeholder={t('filter_value')}
                  value={draftValue}
                  onChange={e => setDraftValue(e.target.value)}
                  onKeyDown={e => { if (e.key === 'Enter') addFilter() }}
                />
                <button className="btn btn-primary btn-sm" onClick={addFilter}>{t('add_btn')}</button>
              </div>
            </div>
          )}
        </div>

        <div className="filter-dropdown" ref={sortRef}>
          <button className="btn btn-ghost btn-sm" onClick={() => setShowSortMenu(!showSortMenu)}>
            <IconArrowsSort size={15} stroke={1.5} /> {t('sort')}
          </button>
          {showSortMenu && (
            <div className="dropdown-menu sort-menu">
              {columns.map(c => (
                <div key={c} className="sort-menu-item">
                  <span>{snakeToLabel(c)}</span>
                  <div className="sort-buttons">
                    <button
                      className={`btn btn-ghost btn-xs${sort?.field === c && sort.direction === 'AscNullsLast' ? ' active' : ''}`}
                      onClick={() => setSort(c, 'AscNullsLast')}
                    >{t('ascending')}</button>
                    <button
                      className={`btn btn-ghost btn-xs${sort?.field === c && sort.direction === 'DescNullsLast' ? ' active' : ''}`}
                      onClick={() => setSort(c, 'DescNullsLast')}
                    >{t('descending')}</button>
                  </div>
                </div>
              ))}
              {sort && (
                <button className="btn btn-ghost btn-sm sort-clear" onClick={() => { onSortChange(null); setShowSortMenu(false) }}>
                  {t('clear_sort')}
                </button>
              )}
            </div>
          )}
        </div>
      </div>

      {(filters.length > 0 || sort) && (
        <div className="filter-chips">
          {filters.map((f, i) => (
            <span key={i} className="filter-chip">
              {snakeToLabel(f.field)} {OPERATORS.find(o => o.value === f.operator)?.label || f.operator} "{f.value}"
              <button className="chip-remove" onClick={() => removeFilter(i)}><IconX size={12} /></button>
            </span>
          ))}
          {sort && (
            <span className="filter-chip sort-chip">
              {t('sort')}: {snakeToLabel(sort.field)} {sort.direction === 'AscNullsLast' ? t('ascending') : t('descending')}
              <button className="chip-remove" onClick={() => onSortChange(null)}><IconX size={12} /></button>
            </span>
          )}
        </div>
      )}
    </div>
  )
}
