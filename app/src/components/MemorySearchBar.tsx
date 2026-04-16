import { useState, useCallback } from 'react'
import { getValidToken } from '../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9093'

interface SearchResult {
  id: string
  text: string
  score: number
  title?: string
  memory_type?: string
  tags?: string[]
  topic_key?: string
}

interface MemorySearchBarProps {
  compact?: boolean
}

export default function MemorySearchBar({ compact }: MemorySearchBarProps) {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<SearchResult[]>([])
  const [loading, setLoading] = useState(false)
  const [searched, setSearched] = useState(false)

  const handleSearch = useCallback(async () => {
    if (!query.trim()) return
    setLoading(true)
    setSearched(true)
    try {
      const token = await getValidToken()
      const res = await fetch(`${API_URL}/learnforge/memory/search`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
        },
        body: JSON.stringify({ query: query.trim(), type: 'course' }),
      })
      if (res.ok) {
        const data = await res.json()
        setResults(data.results || [])
      }
    } catch {
      // silently fail
    } finally {
      setLoading(false)
    }
  }, [query])

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') handleSearch()
  }

  return (
    <div style={{ marginBottom: compact ? 12 : 20 }}>
      {/* Search input */}
      <div style={{
        display: 'flex',
        gap: 8,
        alignItems: 'center',
      }}>
        <div style={{
          flex: 1,
          display: 'flex',
          alignItems: 'center',
          gap: 8,
          padding: '8px 12px',
          border: '1px solid var(--border, #e5e7eb)',
          borderRadius: 8,
          background: 'var(--bg, #fff)',
        }}>
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="var(--text-light, #9ca3af)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <circle cx="11" cy="11" r="8" />
            <path d="M21 21l-4.35-4.35" />
          </svg>
          <input
            type="text"
            value={query}
            onChange={e => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Semantic search courses... (powered by Memorix)"
            style={{
              border: 'none',
              outline: 'none',
              flex: 1,
              fontSize: 13,
              color: 'var(--text, #1f2937)',
              background: 'transparent',
              fontFamily: 'inherit',
            }}
          />
        </div>
        <button
          onClick={handleSearch}
          disabled={loading || !query.trim()}
          style={{
            padding: '8px 16px',
            borderRadius: 8,
            border: '1px solid var(--border, #e5e7eb)',
            background: query.trim() ? 'var(--primary, #4f46e5)' : 'var(--bg, #fff)',
            color: query.trim() ? '#fff' : 'var(--text-light, #9ca3af)',
            fontSize: 13,
            fontWeight: 500,
            cursor: query.trim() ? 'pointer' : 'default',
            fontFamily: 'inherit',
          }}
        >
          {loading ? '...' : 'Search'}
        </button>
      </div>

      {/* Results */}
      {searched && results.length === 0 && !loading && (
        <div style={{
          padding: '12px 0',
          fontSize: 12,
          color: 'var(--text-light, #9ca3af)',
        }}>
          No results found. Memorix will index courses as they are generated.
        </div>
      )}

      {results.length > 0 && (
        <div style={{ marginTop: 12, display: 'flex', flexDirection: 'column', gap: 8 }}>
          {results.map((r, i) => (
            <div key={r.id || i} style={{
              padding: '10px 14px',
              borderRadius: 8,
              border: '1px solid var(--border, #e5e7eb)',
              background: 'var(--bg-card, #fff)',
            }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
                <span style={{ fontSize: 12, fontWeight: 600, color: 'var(--text, #1f2937)' }}>
                  {r.title || r.topic_key || 'Memory'}
                </span>
                <span style={{
                  fontSize: 10,
                  padding: '1px 6px',
                  borderRadius: 4,
                  background: r.score > 0.7 ? 'var(--success-bg, #dcfce7)' : 'var(--neutral-bg, #f1f5f9)',
                  color: r.score > 0.7 ? 'var(--success-text, #166534)' : 'var(--neutral-text, #475569)',
                  fontWeight: 600,
                }}>
                  {Math.round(r.score * 100)}%
                </span>
              </div>
              <div style={{
                fontSize: 11,
                color: 'var(--text-light, #6b7280)',
                lineHeight: 1.5,
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                display: '-webkit-box',
                WebkitLineClamp: 2,
                WebkitBoxOrient: 'vertical',
              }}>
                {r.text}
              </div>
              {r.tags && r.tags.length > 0 && (
                <div style={{ display: 'flex', gap: 4, marginTop: 6, flexWrap: 'wrap' }}>
                  {r.tags.slice(0, 4).map((tag, ti) => (
                    <span key={ti} style={{
                      fontSize: 9,
                      padding: '1px 5px',
                      borderRadius: 3,
                      background: 'var(--info-bg, #dbeafe)',
                      color: 'var(--info-text, #1e40af)',
                    }}>
                      {tag}
                    </span>
                  ))}
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
