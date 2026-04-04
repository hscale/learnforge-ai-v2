import { useState, useEffect, useRef, useCallback } from 'react'
import { gql } from '@apollo/client'
import { client } from '../graphql/client'
import { useLocale } from '../hooks/useLocale'
import { camelToSnake, capitalize } from '../utils/strings'
import type { RelationTarget } from './EditableCell'

interface RelationPickerProps {
  value: string // current UUID or empty
  target: RelationTarget
  onSelect: (id: string | null) => void
  onClose?: () => void
  autoFocus?: boolean
}

// Module-level cache for resolved display names: "singular:id" → label
const nameCache = new Map<string, string>()

export function getCachedName(singular: string, id: string): string | undefined {
  return nameCache.get(`${singular}:${id}`)
}

export default function RelationPicker({ value, target, onSelect, onClose, autoFocus = true }: RelationPickerProps) {
  const { t } = useLocale()
  const [search, setSearch] = useState('')
  const [results, setResults] = useState<{ id: string; label: string; subtitle?: string }[]>([])
  const [loading, setLoading] = useState(false)
  const [highlighted, setHighlighted] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)
  const wrapRef = useRef<HTMLDivElement>(null)
  const debounceRef = useRef<ReturnType<typeof setTimeout>>()

  useEffect(() => {
    if (autoFocus && inputRef.current) inputRef.current.focus()
  }, [autoFocus])

  // Resolve current value on mount
  useEffect(() => {
    if (!value) return
    const cached = nameCache.get(`${target.singular}:${value}`)
    if (cached) {
      setSearch(cached)
      return
    }
    resolveRecord(target, value).then(label => {
      if (label) {
        setSearch(label)
        nameCache.set(`${target.singular}:${value}`, label)
      }
    })
  }, [value, target.singular])

  const doSearch = useCallback(async (q: string) => {
    if (!q.trim()) {
      setResults([])
      return
    }
    setLoading(true)
    try {
      const cap = capitalize(target.singular)
      const labelSnake = camelToSnake(target.labelField)
      const query = gql`
        query($filter: ${cap}FilterInput!) {
          ${target.plural}(filter: $filter, first: 10) {
            edges { node }
          }
        }
      `
      const { data } = await client.query({
        query,
        variables: { filter: { [labelSnake]: { ilike: `%${q}%` } } },
        fetchPolicy: 'network-only',
      })
      const edges = data?.[target.plural]?.edges || data?.[target.singular]?.edges || []
      const items = edges.map((e: { node: Record<string, unknown> }) => {
        const node = e.node
        const label = String(node[labelSnake] || node[target.labelField] || node.name || node.title || node.id || '')
        nameCache.set(`${target.singular}:${node.id}`, label)
        return {
          id: String(node.id),
          label,
          subtitle: findSubtitle(node, labelSnake),
        }
      })
      setResults(items)
      setHighlighted(0)
    } catch {
      setResults([])
    } finally {
      setLoading(false)
    }
  }, [target])

  const handleChange = (val: string) => {
    setSearch(val)
    if (debounceRef.current) clearTimeout(debounceRef.current)
    debounceRef.current = setTimeout(() => doSearch(val), 300)
  }

  const handleSelect = (id: string) => {
    const item = results.find(r => r.id === id)
    if (item) setSearch(item.label)
    onSelect(id)
    onClose?.()
  }

  const handleClear = () => {
    setSearch('')
    setResults([])
    onSelect(null)
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setHighlighted(h => Math.min(h + 1, results.length - 1))
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setHighlighted(h => Math.max(h - 1, 0))
    } else if (e.key === 'Enter' && results.length > 0) {
      e.preventDefault()
      handleSelect(results[highlighted].id)
    } else if (e.key === 'Escape') {
      onClose?.()
    }
  }

  const handleBlur = (e: React.FocusEvent) => {
    // Close only if focus moved outside the picker wrapper
    if (wrapRef.current && !wrapRef.current.contains(e.relatedTarget as Node)) {
      setTimeout(() => onClose?.(), 100)
    }
  }

  return (
    <div className="relation-picker" ref={wrapRef} onClick={e => e.stopPropagation()}>
      <div className="relation-picker-input-wrap">
        <input
          ref={inputRef}
          type="text"
          className="cell-input relation-picker-input"
          value={search}
          onChange={e => handleChange(e.target.value)}
          onKeyDown={handleKeyDown}
          onBlur={handleBlur}
          placeholder={t('search_records') || 'Search...'}
        />
        {value && (
          <button className="relation-picker-clear" onClick={handleClear} title="Clear">&times;</button>
        )}
      </div>
      {(results.length > 0 || loading) && (
        <div className="relation-picker-dropdown">
          {loading && <div className="relation-picker-loading">{t('loading')}</div>}
          {results.map((r, idx) => (
            <div
              key={r.id}
              className={`relation-picker-option${idx === highlighted ? ' highlighted' : ''}`}
              onMouseDown={() => handleSelect(r.id)}
              onMouseEnter={() => setHighlighted(idx)}
            >
              <span className="relation-picker-option-label">{r.label}</span>
              {r.subtitle && <span className="relation-picker-option-sub">{r.subtitle}</span>}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

// Resolve a single record's display name by ID
async function resolveRecord(target: RelationTarget, id: string): Promise<string | null> {
  try {
    const cap = capitalize(target.singular)
    const query = gql`
      query($filter: ${cap}FilterInput!) {
        ${target.singular}(filter: $filter)
      }
    `
    const { data } = await client.query({
      query,
      variables: { filter: { id: { eq: id } } },
      fetchPolicy: 'cache-first',
    })
    const rec = data?.[target.singular]
    if (!rec) return null
    const labelSnake = camelToSnake(target.labelField)
    return String(rec[labelSnake] || rec[target.labelField] || rec.name || rec.title || id.slice(0, 8))
  } catch {
    return null
  }
}

// Batch pending resolution: collects IDs for a short window, then fires one query
const pendingBatches = new Map<string, { ids: Set<string>; resolvers: Map<string, (name: string) => void> }>()
const BATCH_DELAY = 50 // ms

function batchResolve(target: RelationTarget, id: string): Promise<string> {
  const key = `${target.singular}:${target.plural}:${target.labelField}`
  if (!pendingBatches.has(key)) {
    pendingBatches.set(key, { ids: new Set(), resolvers: new Map() })
    setTimeout(() => flushBatch(target, key), BATCH_DELAY)
  }
  const batch = pendingBatches.get(key)!
  batch.ids.add(id)
  return new Promise(resolve => {
    batch.resolvers.set(id, resolve)
  })
}

async function flushBatch(target: RelationTarget, key: string) {
  const batch = pendingBatches.get(key)
  if (!batch) return
  pendingBatches.delete(key)
  const ids = [...batch.ids]
  try {
    const cap = capitalize(target.singular)
    const labelSnake = camelToSnake(target.labelField)
    const query = gql`
      query($filter: ${cap}FilterInput!) {
        ${target.plural}(filter: $filter, first: ${ids.length}) {
          edges { node }
        }
      }
    `
    const { data } = await client.query({
      query,
      variables: { filter: { id: { in: ids } } },
      fetchPolicy: 'network-only',
    })
    const edges = data?.[target.plural]?.edges || data?.[target.singular]?.edges || []
    for (const edge of edges) {
      const node = edge.node
      const nodeId = String(node.id)
      const label = String(node[labelSnake] || node[target.labelField] || node.name || node.title || nodeId.slice(0, 8))
      nameCache.set(`${target.singular}:${nodeId}`, label)
      batch.resolvers.get(nodeId)?.(label)
    }
    // Resolve any IDs not found in batch — fall back to individual lookup
    for (const id of ids) {
      if (!nameCache.has(`${target.singular}:${id}`)) {
        resolveRecord(target, id).then(name => {
          const label = name || id.slice(0, 8)
          nameCache.set(`${target.singular}:${id}`, label)
          batch.resolvers.get(id)?.(label)
        })
      }
    }
  } catch {
    // Batch failed — resolve each individually
    for (const id of ids) {
      resolveRecord(target, id).then(name => {
        batch.resolvers.get(id)?.(name || id.slice(0, 8))
      })
    }
  }
}

// Exported for display-only resolution (used by EditableCell)
export async function resolveRelationName(target: RelationTarget, id: string): Promise<string> {
  const cached = nameCache.get(`${target.singular}:${id}`)
  if (cached) return cached
  const name = await resolveRecord(target, id)
  if (name) {
    nameCache.set(`${target.singular}:${id}`, name)
    return name
  }
  return id.slice(0, 8)
}

function findSubtitle(node: Record<string, unknown>, labelSnake: string): string | undefined {
  // Pick a secondary field for context
  for (const key of ['domain_name', 'emails_primary_email', 'email', 'description', 'status']) {
    if (node[key] && key !== labelSnake) return String(node[key])
  }
  return undefined
}
