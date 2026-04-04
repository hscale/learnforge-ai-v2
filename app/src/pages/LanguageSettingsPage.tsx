import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'

interface Language {
  id: string
  code: string
  label: string
  nativeLabel: string | null
  direction: string
  isDefault: boolean
  isActive: boolean
}

export default function LanguageSettingsPage() {
  const { t } = useLocale()
  const [languages, setLanguages] = useState<Language[]>([])
  const [loading, setLoading] = useState(true)
  const [showAddForm, setShowAddForm] = useState(false)
  const [newLang, setNewLang] = useState({ code: '', label: '', nativeLabel: '', direction: 'ltr', autoTranslate: true })
  const [saving, setSaving] = useState(false)

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

  const getToken = useCallback(() => {
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return ''
    try { return JSON.parse(tokens).accessToken?.token || '' } catch { return '' }
  }, [])

  const fetchLanguages = useCallback(() => {
    const token = getToken()
    if (!token) return
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ languages { id code label nativeLabel direction isDefault isActive } }' }),
    })
      .then(r => r.json())
      .then(d => {
        setLanguages(d?.data?.languages || [])
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [API_URL, getToken])

  useEffect(() => { fetchLanguages() }, [fetchLanguages])

  const handleAddLanguage = async () => {
    const token = getToken()
    if (!token || !newLang.code || !newLang.label) return
    setSaving(true)
    try {
      await fetch(`${API_URL}/metadata`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({
          query: 'mutation($input: AddLanguageInput!) { addLanguage(input: $input) { id code autoTranslateStatus } }',
          variables: { input: newLang },
        }),
      })
      setShowAddForm(false)
      setNewLang({ code: '', label: '', nativeLabel: '', direction: 'ltr', autoTranslate: true })
      fetchLanguages()
    } catch { /* ignore */ }
    setSaving(false)
  }

  const handleRemove = async (id: string) => {
    if (!confirm('Remove this language and all its translations?')) return
    const token = getToken()
    await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({
        query: 'mutation($id: ID!) { removeLanguage(id: $id) { success deletedTranslationCount } }',
        variables: { id },
      }),
    })
    fetchLanguages()
  }

  const handleSetDefault = async (id: string) => {
    const token = getToken()
    await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({
        query: 'mutation($id: ID!, $input: UpdateLanguageInput!) { updateLanguage(id: $id, input: $input) { id isDefault } }',
        variables: { id, input: { isDefault: true } },
      }),
    })
    fetchLanguages()
  }

  return (
    <>
      <div className="settings-page-header">
        <div>
          <h2>{t('languages_title')}</h2>
          <p style={{ color: 'var(--text-light)', margin: '4px 0 0' }}>{t('languages_desc')}</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowAddForm(true)}>{t('add_language')}</button>
      </div>

      {showAddForm && (
        <div className="card" style={{ padding: '16px', marginBottom: '16px' }}>
          <h3 style={{ marginBottom: '12px' }}>{t('add_language_title')}</h3>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: '12px', marginBottom: '12px' }}>
            <div>
              <label className="field-label">{t('language_code')}</label>
              <input className="field-input" value={newLang.code} onChange={e => setNewLang({ ...newLang, code: e.target.value })} placeholder="ja" maxLength={10} />
            </div>
            <div>
              <label className="field-label">{t('language_label')}</label>
              <input className="field-input" value={newLang.label} onChange={e => setNewLang({ ...newLang, label: e.target.value })} placeholder="Japanese" />
            </div>
            <div>
              <label className="field-label">{t('language_native')}</label>
              <input className="field-input" value={newLang.nativeLabel} onChange={e => setNewLang({ ...newLang, nativeLabel: e.target.value })} placeholder="日本語" />
            </div>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '12px', marginBottom: '12px' }}>
            <label style={{ display: 'flex', alignItems: 'center', gap: '6px', cursor: 'pointer' }}>
              <input type="checkbox" checked={newLang.autoTranslate} onChange={e => setNewLang({ ...newLang, autoTranslate: e.target.checked })} />
              {t('auto_translate_label')}
            </label>
            <select className="field-input" value={newLang.direction} onChange={e => setNewLang({ ...newLang, direction: e.target.value })} style={{ width: 'auto' }}>
              <option value="ltr">{t('direction_ltr')}</option>
              <option value="rtl">{t('direction_rtl')}</option>
            </select>
          </div>
          <div style={{ display: 'flex', gap: '8px' }}>
            <button className="btn btn-primary" onClick={handleAddLanguage} disabled={saving || !newLang.code || !newLang.label}>
              {saving ? t('adding') : t('add_language')}
            </button>
            <button className="btn btn-ghost" onClick={() => setShowAddForm(false)}>{t('cancel')}</button>
          </div>
        </div>
      )}

      {loading ? (
        <p>{t('loading')}</p>
      ) : (
        <table className="data-table">
          <thead>
            <tr>
              <th>{t('code')}</th>
              <th>{t('label')}</th>
              <th>{t('native')}</th>
              <th>{t('direction')}</th>
              <th>{t('default')}</th>
              <th>{t('status')}</th>
              <th>{t('actions')}</th>
            </tr>
          </thead>
          <tbody>
            {languages.map(lang => (
              <tr key={lang.id}>
                <td><code>{lang.code}</code></td>
                <td>{lang.label}</td>
                <td>{lang.nativeLabel || '—'}</td>
                <td>{lang.direction.toUpperCase()}</td>
                <td>{lang.isDefault ? <span className="tag tag-success">{t('default')}</span> : '—'}</td>
                <td>{lang.isActive ? <span className="tag tag-success">{t('active')}</span> : <span className="tag">{t('inactive')}</span>}</td>
                <td>
                  {!lang.isDefault && (
                    <div style={{ display: 'flex', gap: '4px' }}>
                      <button className="btn btn-ghost btn-sm" onClick={() => handleSetDefault(lang.id)}>{t('set_default')}</button>
                      <button className="btn btn-ghost btn-sm btn-danger" onClick={() => handleRemove(lang.id)}>{t('remove')}</button>
                    </div>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}
