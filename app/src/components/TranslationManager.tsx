import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'

interface TranslationEntry {
  namespace: string
  key: string
  value: string
  source: string
  isVerified: boolean
}

export default function TranslationManager() {
  const { t, languages } = useLocale()
  const [translations, setTranslations] = useState<TranslationEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [langCode, setLangCode] = useState('en')
  const [namespace, setNamespace] = useState('')
  const [search, setSearch] = useState('')
  const [editingKey, setEditingKey] = useState<string | null>(null)
  const [editValue, setEditValue] = useState('')

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

  const getToken = useCallback(() => {
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return ''
    try { return JSON.parse(tokens).accessToken?.token || '' } catch { return '' }
  }, [])

  const fetchTranslations = useCallback(() => {
    const token = getToken()
    if (!token) return
    setLoading(true)
    const vars: Record<string, string> = { langCode }
    if (namespace) vars.namespace = namespace
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({
        query: '{ translations { namespace key value source isVerified } }',
        variables: vars,
      }),
    })
      .then(r => r.json())
      .then(d => {
        setTranslations(d?.data?.translations || [])
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [API_URL, getToken, langCode, namespace])

  useEffect(() => { fetchTranslations() }, [fetchTranslations])

  const handleSave = async (ns: string, key: string) => {
    const token = getToken()
    if (!token) return
    await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({
        query: 'mutation($input: UpsertTranslationInput!) { upsertTranslation(input: $input) { namespace key value } }',
        variables: { input: { namespace: ns, key, langCode, value: editValue, isVerified: true } },
      }),
    })
    setEditingKey(null)
    fetchTranslations()
  }

  // Get unique namespaces for filter
  const namespaces = [...new Set(translations.map(t => t.namespace))].sort()

  // Filter by search
  const filtered = translations.filter(t =>
    !search || t.key.toLowerCase().includes(search.toLowerCase()) || t.value.toLowerCase().includes(search.toLowerCase())
  )

  const sourceColor = (source: string) => {
    switch (source) {
      case 'ai': return { bg: 'var(--info-bg)', text: 'var(--info-text)' }
      case 'human': return { bg: 'var(--success-bg)', text: 'var(--success-text)' }
      case 'seed': return { bg: 'var(--neutral-bg)', text: 'var(--neutral-text)' }
      default: return { bg: 'var(--neutral-bg)', text: 'var(--neutral-text)' }
    }
  }

  return (
    <>
      <div className="settings-page-header">
        <div>
          <h2>{t('translations')}</h2>
          <p style={{ color: 'var(--text-light)', margin: '4px 0 0' }}>
            {t('translations_desc')} {translations.length} {t('strings_loaded')}.
          </p>
        </div>
      </div>

      {/* Filters */}
      <div style={{ display: 'flex', gap: '8px', marginBottom: '16px', flexWrap: 'wrap' }}>
        <select className="field-input" value={langCode} onChange={e => setLangCode(e.target.value)} style={{ width: 'auto' }}>
          {languages.length > 0 ? (
            languages.map(l => <option key={l.code} value={l.code}>{l.label} ({l.code})</option>)
          ) : (
            <>
              <option value="en">{t('english')}</option>
              <option value="vi">{t('vietnamese')}</option>
            </>
          )}
        </select>
        <select className="field-input" value={namespace} onChange={e => setNamespace(e.target.value)} style={{ width: 'auto' }}>
          <option value="">{t('all_namespaces')}</option>
          {namespaces.map(ns => <option key={ns} value={ns}>{ns}</option>)}
        </select>
        <input
          className="field-input"
          placeholder={t('search_translations')}
          value={search}
          onChange={e => setSearch(e.target.value)}
          style={{ flex: 1, minWidth: '200px' }}
        />
      </div>

      {loading ? (
        <p>{t('loading')}</p>
      ) : (
        <div style={{ maxHeight: '600px', overflow: 'auto' }}>
          <table className="data-table">
            <thead>
              <tr>
                <th style={{ width: '100px' }}>{t('namespace')}</th>
                <th style={{ width: '200px' }}>{t('key')}</th>
                <th>{t('value')}</th>
                <th style={{ width: '60px' }}>{t('source')}</th>
                <th style={{ width: '60px' }}>{t('verified')}</th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((tr) => {
                const fullKey = `${tr.namespace}.${tr.key}`
                const isEditing = editingKey === fullKey
                const sc = sourceColor(tr.source)
                return (
                  <tr key={fullKey}>
                    <td><code style={{ fontSize: '11px' }}>{tr.namespace}</code></td>
                    <td><code style={{ fontSize: '11px' }}>{tr.key}</code></td>
                    <td>
                      {isEditing ? (
                        <div style={{ display: 'flex', gap: '4px' }}>
                          <input
                            className="field-input"
                            value={editValue}
                            onChange={e => setEditValue(e.target.value)}
                            autoFocus
                            onKeyDown={e => { if (e.key === 'Enter') handleSave(tr.namespace, tr.key); if (e.key === 'Escape') setEditingKey(null) }}
                            style={{ flex: 1 }}
                          />
                          <button className="btn btn-primary btn-sm" onClick={() => handleSave(tr.namespace, tr.key)}>{t('save')}</button>
                          <button className="btn btn-ghost btn-sm" onClick={() => setEditingKey(null)}>{t('cancel')}</button>
                        </div>
                      ) : (
                        <span
                          onClick={() => { setEditingKey(fullKey); setEditValue(tr.value) }}
                          style={{ cursor: 'pointer' }}
                          title={t('click_to_edit')}
                        >
                          {tr.value}
                        </span>
                      )}
                    </td>
                    <td>
                      <span className="tag" style={{ background: sc.bg, color: sc.text, fontSize: '10px' }}>
                        {tr.source}
                      </span>
                    </td>
                    <td style={{ textAlign: 'center' }}>
                      {tr.isVerified ? '✓' : '—'}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </>
  )
}
