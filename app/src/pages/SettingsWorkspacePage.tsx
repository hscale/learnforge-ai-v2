import { useState, useEffect } from 'react'
import { useLocale } from '../hooks/useLocale'
import { useAuth } from '../hooks/useAuth'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

function getToken(): string {
  try {
    const raw = localStorage.getItem('bpms_tokens')
    return raw ? JSON.parse(raw).accessToken?.token || '' : ''
  } catch { return '' }
}

async function gqlFetch(query: string, variables?: Record<string, unknown>) {
  const token = getToken()
  const res = await fetch(`${API_URL}/graphql`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    body: JSON.stringify({ query, variables }),
  })
  return res.json()
}

const TIMEZONES = [
  'UTC', 'America/New_York', 'America/Chicago', 'America/Denver', 'America/Los_Angeles',
  'America/Sao_Paulo', 'Europe/London', 'Europe/Paris', 'Europe/Berlin', 'Europe/Moscow',
  'Asia/Dubai', 'Asia/Kolkata', 'Asia/Bangkok', 'Asia/Ho_Chi_Minh', 'Asia/Singapore',
  'Asia/Shanghai', 'Asia/Tokyo', 'Asia/Seoul', 'Australia/Sydney', 'Australia/Melbourne',
  'Pacific/Auckland', 'Africa/Cairo', 'Africa/Johannesburg', 'America/Toronto', 'America/Mexico_City',
]

const CURRENCIES = ['USD', 'EUR', 'VND', 'GBP', 'JPY', 'KRW', 'CNY', 'SGD', 'AUD', 'CAD', 'CHF', 'INR']
const DATE_FORMATS = ['YYYY-MM-DD', 'DD/MM/YYYY', 'MM/DD/YYYY']

interface WorkspaceData {
  id: string
  displayName: string
  logo: string
  timezone: string
  defaultCurrency: string
  dateFormat: string
}

export default function SettingsWorkspacePage() {
  const { t } = useLocale()
  const { user: _user } = useAuth()

  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [msg, setMsg] = useState('')
  const [error, setError] = useState('')
  const [userRole, setUserRole] = useState('')

  const [original, setOriginal] = useState<WorkspaceData | null>(null)
  const [displayName, setDisplayName] = useState('')
  const [logo, setLogo] = useState('')
  const [timezone, setTimezone] = useState('UTC')
  const [defaultCurrency, setDefaultCurrency] = useState('USD')
  const [dateFormat, setDateFormat] = useState('YYYY-MM-DD')

  const [deleting, setDeleting] = useState(false)

  const canEdit = userRole === 'super_admin' || userRole === 'admin' || userRole === 'owner'

  useEffect(() => {
    Promise.all([
      gqlFetch('{ currentWorkspace { id displayName logo timezone defaultCurrency dateFormat } }'),
      gqlFetch('{ currentUser { id role } }'),
    ]).then(([wsRes, userRes]) => {
      const ws = wsRes?.data?.currentWorkspace
      if (ws) {
        setOriginal(ws)
        setDisplayName(ws.displayName || '')
        setLogo(ws.logo || '')
        setTimezone(ws.timezone || 'UTC')
        setDefaultCurrency(ws.defaultCurrency || 'USD')
        setDateFormat(ws.dateFormat || 'YYYY-MM-DD')
      }
      const role = userRes?.data?.currentUser?.role || ''
      setUserRole(role)
      setLoading(false)
    }).catch(() => setLoading(false))
  }, [])

  const handleSave = async () => {
    setMsg('')
    setError('')
    setSaving(true)
    try {
      const input: Record<string, string> = {}
      if (displayName !== (original?.displayName || '')) input.displayName = displayName
      if (logo !== (original?.logo || '')) input.logo = logo
      if (timezone !== (original?.timezone || 'UTC')) input.timezone = timezone
      if (defaultCurrency !== (original?.defaultCurrency || 'USD')) input.defaultCurrency = defaultCurrency
      if (dateFormat !== (original?.dateFormat || 'YYYY-MM-DD')) input.dateFormat = dateFormat

      if (Object.keys(input).length === 0) {
        setSaving(false)
        return
      }

      const res = await gqlFetch(
        'mutation($input: UpdateWorkspaceInput!) { updateWorkspace(input: $input) { id displayName } }',
        { input },
      )
      if (res?.errors) {
        setError(res.errors[0]?.message || t('save_failed'))
      } else {
        setMsg(t('workspace_saved'))
        setOriginal({ ...original!, ...input })
        setTimeout(() => setMsg(''), 3000)
      }
    } catch {
      setError(t('save_failed'))
    } finally {
      setSaving(false)
    }
  }

  const handleDelete = async () => {
    if (!window.confirm(t('delete_workspace_confirm'))) return
    setDeleting(true)
    try {
      const res = await gqlFetch('mutation { deleteWorkspace { success } }')
      if (res?.errors) {
        setError(res.errors[0]?.message || t('delete_failed'))
      } else {
        setMsg(t('workspace_deleted'))
        localStorage.removeItem('bpms_tokens')
        setTimeout(() => { window.location.href = '/login' }, 1000)
      }
    } catch {
      setError(t('delete_failed'))
    } finally {
      setDeleting(false)
    }
  }

  if (loading) return <div style={{ padding: 24, color: 'var(--text-light)' }}>{t('loading')}</div>

  return (
    <div>
      <div className="settings-section">
        <h2>{t('workspace_settings')}</h2>
        <p>{canEdit ? t('workspace_settings_desc') : t('admin_only')}</p>
      </div>

      {msg && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--success-bg)', color: 'var(--success-text)', fontSize: 13 }}>{msg}</div>}
      {error && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--error-bg)', color: 'var(--error-text)', fontSize: 13 }}>{error}</div>}

      <div className="settings-form">
        <div className="settings-field">
          <label>{t('workspace_name_field')}</label>
          <input
            value={displayName}
            onChange={e => setDisplayName(e.target.value)}
            disabled={!canEdit}
          />
        </div>

        <div className="settings-field">
          <label>{t('logo_url')}</label>
          <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
            {logo && (
              <img
                src={logo}
                alt="Logo"
                style={{ width: 40, height: 40, borderRadius: 6, objectFit: 'contain', border: '1px solid var(--border)', background: 'var(--bg-input)' }}
                onError={e => { (e.target as HTMLImageElement).style.display = 'none' }}
              />
            )}
            <input
              style={{ flex: 1 }}
              value={logo}
              onChange={e => setLogo(e.target.value)}
              disabled={!canEdit}
              placeholder="https://... or upload below"
            />
          </div>
          {canEdit && (
            <div style={{ marginTop: 6 }}>
              <label className="btn btn-ghost btn-sm" style={{ cursor: 'pointer', display: 'inline-flex', alignItems: 'center', gap: 4, fontSize: 12 }}>
                {t('upload_logo') || 'Upload image'}
                <input
                  type="file"
                  accept="image/*"
                  style={{ display: 'none' }}
                  onChange={e => {
                    const file = e.target.files?.[0]
                    if (!file || file.size > 500_000) { alert('Max 500KB'); return }
                    const reader = new FileReader()
                    reader.onload = () => setLogo(reader.result as string)
                    reader.readAsDataURL(file)
                  }}
                />
              </label>
              {logo && (
                <button className="btn btn-ghost btn-sm" style={{ fontSize: 12, color: 'var(--danger)', marginLeft: 8 }} onClick={() => setLogo('')}>
                  {t('remove') || 'Remove'}
                </button>
              )}
            </div>
          )}
        </div>

        <div className="settings-field">
          <label>{t('timezone_field')}</label>
          <select value={timezone} onChange={e => setTimezone(e.target.value)} disabled={!canEdit}>
            {TIMEZONES.map(tz => <option key={tz} value={tz}>{tz}</option>)}
          </select>
        </div>

        <div className="settings-field">
          <label>{t('currency_field')}</label>
          <select value={defaultCurrency} onChange={e => setDefaultCurrency(e.target.value)} disabled={!canEdit}>
            {CURRENCIES.map(c => <option key={c} value={c}>{c}</option>)}
          </select>
        </div>

        <div className="settings-field">
          <label>{t('date_format_field')}</label>
          <select value={dateFormat} onChange={e => setDateFormat(e.target.value)} disabled={!canEdit}>
            {DATE_FORMATS.map(f => <option key={f} value={f}>{f}</option>)}
          </select>
        </div>

        {canEdit && (
          <div className="settings-save-row">
            <button className="btn btn-primary btn-sm" onClick={handleSave} disabled={saving}>
              {saving ? t('saving') : t('save')}
            </button>
          </div>
        )}
      </div>

      {canEdit && (
        <div className="settings-danger-zone">
          <h3>{t('danger_zone')}</h3>
          <p style={{ fontSize: 13, color: 'var(--error-text)', marginBottom: 12 }}>
            {t('delete_workspace_confirm')}
          </p>
          <button className="btn btn-danger btn-sm" onClick={handleDelete} disabled={deleting}>
            {deleting ? t('loading') : t('delete')}
          </button>
        </div>
      )}
    </div>
  )
}
