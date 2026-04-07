import { useState, useEffect } from 'react'
import { useLocale } from '../../hooks/useLocale'
import { getValidToken } from '../../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

const KNOWN_MODULES = ['crm', 'hrm', 'project', 'finance', 'inventory', 'document', 'helpdesk', 'procurement', 'marketing']

interface Settings {
  platformName: string
  signupEnabled: boolean
  allowedEmailDomains: string[]
  defaultModules: string[]
}

export default function PlatformSettingsPage() {
  const { t } = useLocale()
  const [settings, setSettings] = useState<Settings | null>(null)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [domainInput, setDomainInput] = useState('')

  useEffect(() => {
    async function load() {
      try {
        const token = await getValidToken()
        const res = await fetch(`${API_URL}/platform/api/settings`, {
          headers: { Authorization: `Bearer ${token}` },
        })
        setSettings(await res.json())
      } catch {
        // ignore
      } finally {
        setLoading(false)
      }
    }
    load()
  }, [])

  const save = async () => {
    if (!settings) return
    setSaving(true)
    setSaved(false)
    try {
      const token = await getValidToken()
      const res = await fetch(`${API_URL}/platform/api/settings`, {
        method: 'PATCH',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify(settings),
      })
      setSettings(await res.json())
      setSaved(true)
      setTimeout(() => setSaved(false), 3000)
    } catch {
      // ignore
    } finally {
      setSaving(false)
    }
  }

  const addDomain = () => {
    if (!settings || !domainInput.trim()) return
    const domain = domainInput.trim().toLowerCase()
    if (settings.allowedEmailDomains.includes(domain)) return
    setSettings({ ...settings, allowedEmailDomains: [...settings.allowedEmailDomains, domain] })
    setDomainInput('')
  }

  const removeDomain = (domain: string) => {
    if (!settings) return
    setSettings({ ...settings, allowedEmailDomains: settings.allowedEmailDomains.filter(d => d !== domain) })
  }

  const toggleModule = (mod: string) => {
    if (!settings) return
    const modules = settings.defaultModules.includes(mod)
      ? settings.defaultModules.filter(m => m !== mod)
      : [...settings.defaultModules, mod]
    setSettings({ ...settings, defaultModules: modules })
  }

  if (loading) return <div className="platform-loading">{t('loading')}</div>
  if (!settings) return <div className="platform-empty">{t('error_loading')}</div>

  return (
    <div>
      <h1 className="platform-page-title">{t('platform_settings')}</h1>
      <div className="platform-form">
        {/* Platform Name */}
        <div className="platform-form-group">
          <label className="platform-form-label">{t('platform_name_label')}</label>
          <input
            className="platform-form-input"
            value={settings.platformName}
            onChange={e => setSettings({ ...settings, platformName: e.target.value })}
          />
        </div>

        {/* Signup Enabled */}
        <div className="platform-form-group">
          <label className="platform-form-label">{t('signup_enabled_label')}</label>
          <div className="platform-toggle" onClick={() => setSettings({ ...settings, signupEnabled: !settings.signupEnabled })}>
            <div className={`platform-toggle-track ${settings.signupEnabled ? 'on' : ''}`} />
            <span style={{ fontSize: 13, color: 'var(--text)' }}>
              {settings.signupEnabled ? t('enabled') : t('disabled')}
            </span>
          </div>
        </div>

        {/* Allowed Email Domains */}
        <div className="platform-form-group">
          <label className="platform-form-label">{t('allowed_domains_label')}</label>
          <div className="platform-form-hint">{t('allowed_domains_hint')}</div>
          <div style={{ display: 'flex', gap: 8, marginTop: 8 }}>
            <input
              className="platform-form-input"
              style={{ flex: 1 }}
              placeholder={t('add_domain')}
              value={domainInput}
              onChange={e => setDomainInput(e.target.value)}
              onKeyDown={e => e.key === 'Enter' && addDomain()}
            />
            <button className="platform-btn primary" onClick={addDomain}>+</button>
          </div>
          <div className="platform-tags">
            {settings.allowedEmailDomains.map(domain => (
              <span key={domain} className="platform-tag">
                {domain}
                <button onClick={() => removeDomain(domain)}>×</button>
              </span>
            ))}
          </div>
        </div>

        {/* Default Modules */}
        <div className="platform-form-group">
          <label className="platform-form-label">{t('default_modules_label')}</label>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 8 }}>
            {KNOWN_MODULES.map(mod => (
              <label key={mod} style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 13, cursor: 'pointer', color: 'var(--text)' }}>
                <input
                  type="checkbox"
                  checked={settings.defaultModules.includes(mod)}
                  onChange={() => toggleModule(mod)}
                  style={{ accentColor: 'var(--primary)' }}
                />
                {mod.toUpperCase()}
              </label>
            ))}
          </div>
        </div>

        {/* Save */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <button className="platform-btn primary" onClick={save} disabled={saving}>
            {saving ? '...' : t('save_settings')}
          </button>
          {saved && <span style={{ color: 'var(--success-text)', fontSize: 13 }}>{t('settings_saved')}</span>}
        </div>
      </div>
    </div>
  )
}
