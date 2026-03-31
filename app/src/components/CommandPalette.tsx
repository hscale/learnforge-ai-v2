import { useState, useEffect, useRef, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { client, metaClient } from '../graphql/client'
import { IconSearch, IconArrowRight } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

interface SearchResult {
  id: string
  label: string
  subtitle: string
  singular: string
  type: string
}

interface ObjectMeta {
  nameSingular: string
  namePlural: string
  labelSingular: string
  labelPlural: string
}

const OBJECTS_QUERY = gql`
  query {
    objects {
      edges {
        node {
          nameSingular
          namePlural
          labelSingular
          labelPlural
        }
      }
    }
  }
`

export default function CommandPalette() {
  const { t } = useLocale()
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<SearchResult[]>([])
  const [selectedIdx, setSelectedIdx] = useState(0)
  const [loading, setLoading] = useState(false)
  const [objects, setObjects] = useState<ObjectMeta[]>([])
  const inputRef = useRef<HTMLInputElement>(null)
  const navigate = useNavigate()
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  // Fetch object metadata once
  useEffect(() => {
    metaClient.query({ query: OBJECTS_QUERY }).then(({ data }) => {
      const objs = data?.objects?.edges?.map(
        (e: { node: ObjectMeta }) => e.node
      ) || []
      setObjects(objs)
    }).catch(() => {})
  }, [])

  // Global keyboard shortcut
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
        e.preventDefault()
        setOpen(prev => !prev)
      }
      if (e.key === 'Escape' && open) {
        setOpen(false)
      }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [open])

  // Focus input when opened
  useEffect(() => {
    if (open) {
      setQuery('')
      setResults([])
      setSelectedIdx(0)
      setTimeout(() => inputRef.current?.focus(), 50)
    }
  }, [open])

  // Search across all objects
  const doSearch = useCallback(async (q: string) => {
    if (!q.trim() || objects.length === 0) {
      setResults([])
      setLoading(false)
      return
    }
    setLoading(true)

    const allResults: SearchResult[] = []

    // Navigation results (always available)
    for (const obj of objects) {
      if (obj.labelPlural.toLowerCase().includes(q.toLowerCase())) {
        allResults.push({
          id: `nav-${obj.namePlural}`,
          label: obj.labelPlural,
          subtitle: t('go_to_list'),
          singular: obj.nameSingular,
          type: 'navigation',
        })
      }
    }

    // Search records across searchable objects
    const searchable = objects.slice(0, 5) // limit to first 5 objects for speed
    const promises = searchable.map(async (obj) => {
      try {
        const searchQuery = gql`
          query($filter: ${capitalize(obj.nameSingular)}FilterInput) {
            ${obj.nameSingular}(filter: $filter, first: 5) {
              edges { node }
            }
          }
        `
        // Try searching without filter first (just get records and filter client-side)
        const { data } = await client.query({
          query: searchQuery,
          variables: {},
          fetchPolicy: 'network-only',
        })
        const edges = data?.[obj.nameSingular]?.edges || []
        for (const edge of edges) {
          const rec = edge.node
          const name = String(rec.name || rec.name_first_name || rec.title || rec.subject || '')
          if (name.toLowerCase().includes(q.toLowerCase())) {
            allResults.push({
              id: rec.id,
              label: name || 'Untitled',
              subtitle: obj.labelSingular,
              singular: obj.nameSingular,
              type: 'record',
            })
          }
        }
      } catch {
        // Skip objects that fail
      }
    })

    await Promise.allSettled(promises)
    setResults(allResults.slice(0, 20))
    setSelectedIdx(0)
    setLoading(false)
  }, [objects, t])

  // Debounced search
  useEffect(() => {
    if (debounceRef.current) clearTimeout(debounceRef.current)
    if (!query.trim()) {
      setResults([])
      return
    }
    debounceRef.current = setTimeout(() => doSearch(query), 250)
    return () => { if (debounceRef.current) clearTimeout(debounceRef.current) }
  }, [query, doSearch])

  const handleSelect = (result: SearchResult) => {
    setOpen(false)
    if (result.type === 'navigation') {
      const obj = objects.find(o => `nav-${o.namePlural}` === result.id)
      if (obj) navigate(`/objects/${obj.namePlural}`)
    } else {
      navigate(`/object/${result.singular}/${result.id}`)
    }
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setSelectedIdx(prev => Math.min(prev + 1, results.length - 1))
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setSelectedIdx(prev => Math.max(prev - 1, 0))
    } else if (e.key === 'Enter' && results[selectedIdx]) {
      handleSelect(results[selectedIdx])
    }
  }

  if (!open) return null

  return (
    <div className="command-overlay" onClick={() => setOpen(false)}>
      <div className="command-palette" onClick={e => e.stopPropagation()}>
        <div className="command-input-row">
          <IconSearch size={18} stroke={1.5} className="command-search-icon" />
          <input
            ref={inputRef}
            type="text"
            className="command-input"
            placeholder={t('search') + '...'}

            value={query}
            onChange={e => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
          />
          <kbd className="command-kbd">ESC</kbd>
        </div>

        {loading && <div className="command-loading">{t('searching')}</div>}

        {results.length > 0 && (
          <div className="command-results">
            {results.map((r, i) => (
              <div
                key={r.id}
                className={`command-result${i === selectedIdx ? ' selected' : ''}`}
                onClick={() => handleSelect(r)}
                onMouseEnter={() => setSelectedIdx(i)}
              >
                <div className="command-result-left">
                  <span className="command-result-label">{r.label}</span>
                  <span className="command-result-sub">{r.subtitle}</span>
                </div>
                <IconArrowRight size={14} stroke={1.5} className="command-result-arrow" />
              </div>
            ))}
          </div>
        )}

        {!loading && query.trim() && results.length === 0 && (
          <div className="command-empty">{t('no_results')}</div>
        )}
      </div>
    </div>
  )
}

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1)
}
