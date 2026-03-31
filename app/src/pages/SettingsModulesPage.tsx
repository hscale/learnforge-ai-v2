import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'

const MODULE_INFO: Record<string, { description: string; objects: number; icon: string }> = {
  crm: { description: 'Customer Relationship Management', objects: 5, icon: '\u{1F465}' },
  hrm: { description: 'Human Resource Management', objects: 5, icon: '\u{1F3E2}' },
  project: { description: 'Project Management (PMBOK 8)', objects: 9, icon: '\u{1F4CB}' },
  finance: { description: 'Financial Management', objects: 5, icon: '\u{1F4B0}' },
  inventory: { description: 'Inventory & Warehouse', objects: 5, icon: '\u{1F4E6}' },
  document: { description: 'Document Management', objects: 4, icon: '\u{1F4C4}' },
  helpdesk: { description: 'Helpdesk & Support', objects: 4, icon: '\u{1F3AB}' },
  procurement: { description: 'Procurement & Vendors', objects: 4, icon: '\u{1F6D2}' },
  marketing: { description: 'Marketing & Campaigns', objects: 5, icon: '\u{1F4E2}' },
}

interface ModuleData {
  name: string
  status: string
}

export default function SettingsModulesPage() {
  const { t } = useLocale()
  const [modules, setModules] = useState<ModuleData[]>([])
  const [loading, setLoading] = useState(true)
  const [actionLoading, setActionLoading] = useState<string | null>(null)

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

  const getToken = (): string => {
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return ''
    try { return JSON.parse(tokens).accessToken?.token || '' } catch { return '' }
  }

  const metaFetch = useCallback(async (query: string, variables?: Record<string, unknown>) => {
    const token = getToken()
    const res = await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query, variables }),
    })
    return res.json()
  }, [API_URL])

  const fetchModules = useCallback(async () => {
    try {
      const data = await metaFetch('{ availableModules { name status } }')
      const mods = data?.data?.availableModules || []
      // Build full list from MODULE_INFO, merging with API response
      const allModules: ModuleData[] = Object.keys(MODULE_INFO).map(name => {
        const found = mods.find((m: ModuleData) => m.name === name)
        return { name, status: found?.status || 'available' }
      })
      setModules(allModules)
    } catch {
      // Fallback: show all as available
      setModules(Object.keys(MODULE_INFO).map(name => ({ name, status: 'available' })))
    }
    setLoading(false)
  }, [metaFetch])

  useEffect(() => { fetchModules() }, [fetchModules])

  const handleInstall = async (moduleName: string) => {
    setActionLoading(moduleName)
    try {
      await metaFetch(
        'mutation($name: String!) { installModule(name: $name) { success } }',
        { name: moduleName }
      )
      await fetchModules()
    } catch { /* ignore */ }
    setActionLoading(null)
  }

  const handleDeactivate = async (moduleName: string) => {
    setActionLoading(moduleName)
    try {
      await metaFetch(
        'mutation($name: String!) { deactivateModule(name: $name) { success } }',
        { name: moduleName }
      )
      await fetchModules()
    } catch { /* ignore */ }
    setActionLoading(null)
  }

  const handleReactivate = async (moduleName: string) => {
    setActionLoading(moduleName)
    try {
      await metaFetch(
        'mutation($name: String!) { reactivateModule(name: $name) { success } }',
        { name: moduleName }
      )
      await fetchModules()
    } catch { /* ignore */ }
    setActionLoading(null)
  }

  const statusBadge = (status: string) => {
    const s = status.toLowerCase()
    if (s === 'installed' || s === 'active') {
      return { background: 'var(--success-bg)', color: 'var(--success-text)' }
    }
    if (s === 'deactivated' || s === 'inactive') {
      return { background: 'var(--warning-bg)', color: 'var(--warning-text)' }
    }
    return { background: 'var(--neutral-bg)', color: 'var(--neutral-text)' }
  }

  const statusLabel = (status: string) => {
    const s = status.toLowerCase()
    if (s === 'installed' || s === 'active') return t('module_status_installed')
    if (s === 'deactivated' || s === 'inactive') return t('module_status_deactivated')
    return t('module_status_available')
  }

  if (loading) {
    return <div style={{ color: 'var(--text-light)', fontSize: 13 }}>{t('loading')}</div>
  }

  return (
    <div>
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>{t('modules_title')}</h2>
      <p style={{ color: 'var(--text-light)', fontSize: 13, marginBottom: 20 }}>{t('modules_desc')}</p>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 16 }}>
        {modules.map(mod => {
          const info = MODULE_INFO[mod.name]
          if (!info) return null
          const s = mod.status.toLowerCase()
          const isInstalled = s === 'installed' || s === 'active'
          const isDeactivated = s === 'deactivated' || s === 'inactive'
          const isLoading = actionLoading === mod.name

          return (
            <div
              key={mod.name}
              style={{
                background: 'var(--bg-card)',
                border: '1px solid var(--border)',
                borderRadius: 8,
                padding: 16,
                display: 'flex',
                flexDirection: 'column',
                gap: 12,
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                  <span style={{ fontSize: 24 }}>{info.icon}</span>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 14 }}>
                      {t(`module_${mod.name}`) || mod.name}
                    </div>
                    <div style={{ fontSize: 12, color: 'var(--text-light)' }}>
                      {info.objects} {t('module_objects')}
                    </div>
                  </div>
                </div>
                <span
                  style={{
                    ...statusBadge(mod.status),
                    padding: '2px 8px',
                    borderRadius: 4,
                    fontSize: 11,
                    fontWeight: 500,
                  }}
                >
                  {statusLabel(mod.status)}
                </span>
              </div>
              <div style={{ fontSize: 12, color: 'var(--text-light)', flex: 1 }}>
                {info.description}
              </div>
              <div>
                {!isInstalled && !isDeactivated && (
                  <button
                    className="btn btn-primary"
                    style={{ fontSize: 12, padding: '6px 16px' }}
                    disabled={isLoading}
                    onClick={() => handleInstall(mod.name)}
                  >
                    {isLoading ? t('installing') : t('install_module')}
                  </button>
                )}
                {isInstalled && (
                  <button
                    className="btn btn-ghost"
                    style={{ fontSize: 12, padding: '6px 16px', color: 'var(--danger)' }}
                    disabled={isLoading}
                    onClick={() => handleDeactivate(mod.name)}
                  >
                    {t('deactivate_module')}
                  </button>
                )}
                {isDeactivated && (
                  <button
                    className="btn btn-primary"
                    style={{ fontSize: 12, padding: '6px 16px' }}
                    disabled={isLoading}
                    onClick={() => handleReactivate(mod.name)}
                  >
                    {t('reactivate_module')}
                  </button>
                )}
              </div>
            </div>
          )
        })}
      </div>
    </div>
  )
}
