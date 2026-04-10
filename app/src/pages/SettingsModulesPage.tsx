import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'

interface ModuleData {
  name: string
  status: string // from availableModules
}

interface ModuleDef {
  id: string
  name: string
  version: string
  description: string
  icon: string
  source: string // builtin, ai, template
  isActive: boolean
  objectCount: number
}

interface PreviewField { name: string; label: string; type: string }
interface PreviewObject {
  nameSingular: string; namePlural: string; labelSingular: string; labelPlural: string
  description: string; icon: string; fields: PreviewField[]; fieldCount: number
}
interface PreviewRelation { type: string; sourceObject: string; sourceField: string; targetObject: string }
interface ModulePreview {
  name: string; description: string; objects: PreviewObject[]; relations: PreviewRelation[]
  objectCount: number; manifest: string
}
interface OperationResult { success: boolean; message: string }

const SOURCE_BADGE: Record<string, { bg: string; text: string; label: string }> = {
  builtin: { bg: 'var(--info-bg)', text: 'var(--info-text)', label: 'module_source_builtin' },
  ai: { bg: 'var(--purple-bg)', text: 'var(--purple-text)', label: 'module_source_ai' },
  template: { bg: 'var(--success-bg)', text: 'var(--success-text)', label: 'module_source_template' },
  user: { bg: 'var(--neutral-bg)', text: 'var(--neutral-text)', label: 'module_source_custom' },
}

export default function SettingsModulesPage() {
  const { t } = useLocale()
  const [modules, setModules] = useState<ModuleData[]>([])
  const [definitions, setDefinitions] = useState<ModuleDef[]>([])
  const [loading, setLoading] = useState(true)
  const [actionLoading, setActionLoading] = useState<string | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [createDesc, setCreateDesc] = useState('')
  const [creating, setCreating] = useState(false)
  const [createResult, setCreateResult] = useState<OperationResult | null>(null)
  const [preview, setPreview] = useState<ModulePreview | null>(null)
  const [installing, setInstalling] = useState(false)

  const resetCreateState = useCallback(() => {
    setShowCreate(false); setCreateDesc(''); setCreateResult(null); setPreview(null)
  }, [])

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
      const [modsRes, defsRes] = await Promise.all([
        metaFetch('{ availableModules { name status } }'),
        metaFetch('{ moduleDefinitions { id name version description icon source isActive objectCount } }'),
      ])
      setModules(modsRes?.data?.availableModules || [])
      setDefinitions(defsRes?.data?.moduleDefinitions || [])
    } catch { /* ignore */ }
    setLoading(false)
  }, [metaFetch])

  useEffect(() => { fetchModules() }, [fetchModules])

  const clearTranslationCache = () => {
    Object.keys(localStorage).forEach(k => {
      if (k.startsWith('bpms_i18n_')) localStorage.removeItem(k)
    })
  }

  const handleInstall = async (moduleName: string) => {
    setActionLoading(moduleName)
    const res = await metaFetch('mutation { installModule }', { module: moduleName })
    if (res?.errors?.[0]?.message) {
      alert(res.errors[0].message)
    }
    clearTranslationCache()
    await fetchModules()
    setActionLoading(null)
  }

  const handleDeactivate = async (moduleName: string) => {
    setActionLoading(moduleName)
    await metaFetch('mutation { deactivateModule }', { module: moduleName })
    clearTranslationCache()
    await fetchModules()
    setActionLoading(null)
  }

  const handleReactivate = async (moduleName: string) => {
    setActionLoading(moduleName)
    await metaFetch('mutation { reactivateModule }', { module: moduleName })
    clearTranslationCache()
    await fetchModules()
    setActionLoading(null)
  }

  const handleUninstall = async (moduleName: string) => {
    if (!confirm(t('confirm_uninstall_module'))) return
    setActionLoading(moduleName)
    await metaFetch('mutation { uninstallModule }', { module: moduleName })
    clearTranslationCache()
    await fetchModules()
    setActionLoading(null)
  }

  const handleGeneratePreview = async () => {
    if (!createDesc.trim()) return
    setCreating(true)
    setCreateResult(null)
    setPreview(null)
    try {
      const res = await metaFetch('mutation { generateModulePreview }', { description: createDesc })
      const data = res?.data?.generateModulePreview
      if (data) {
        setPreview(data)
      } else {
        setCreateResult({ success: false, message: res?.errors?.[0]?.message || t('preview_failed') })
      }
    } catch (e) {
      setCreateResult({ success: false, message: `${e}` })
    }
    setCreating(false)
  }

  const handleInstallFromPreview = async () => {
    if (!preview?.manifest) return
    setInstalling(true)
    setCreateResult(null)
    try {
      const res = await metaFetch('mutation { installModuleFromManifest }', { manifest: preview.manifest })
      if (res?.data?.installModuleFromManifest?.success) {
        clearTranslationCache()
        setCreateResult({ success: true, message: t('module_installed') })
        setTimeout(() => { fetchModules(); resetCreateState() }, 1500)
      } else {
        setCreateResult({ success: false, message: res?.errors?.[0]?.message || t('install_failed') })
      }
    } catch (e) {
      setCreateResult({ success: false, message: `${e}` })
    }
    setInstalling(false)
  }

  const statusBadge = (status: string) => {
    const s = status.toLowerCase()
    if (s === 'installed' || s === 'active') return { background: 'var(--success-bg)', color: 'var(--success-text)' }
    if (s === 'deactivated' || s === 'inactive') return { background: 'var(--warning-bg)', color: 'var(--warning-text)' }
    return { background: 'var(--neutral-bg)', color: 'var(--neutral-text)' }
  }

  const statusLabel = (status: string) => {
    const s = status.toLowerCase()
    if (s === 'installed' || s === 'active') return t('module_status_installed')
    if (s === 'deactivated' || s === 'inactive') return t('module_status_deactivated')
    return t('module_status_available')
  }

  // Merge definitions with install status
  const mergedModules = definitions.map(def => {
    const installed = modules.find(m => m.name === def.name)
    return { ...def, status: installed?.status || 'available' }
  })
  // Add any installed modules not in definitions (legacy)
  for (const mod of modules) {
    if (!definitions.find(d => d.name === mod.name)) {
      mergedModules.push({
        id: '', name: mod.name, version: '1.0.0', description: '',
        icon: '', source: 'builtin', isActive: true, objectCount: 0,
        status: mod.status,
      })
    }
  }

  if (loading) return <div style={{ color: 'var(--text-light)', fontSize: 13 }}>{t('loading')}</div>

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <div>
          <h2 style={{ fontSize: 20, fontWeight: 600, margin: 0 }}>{t('modules_title')}</h2>
          <p style={{ color: 'var(--text-light)', fontSize: 13, margin: '4px 0 0' }}>{t('modules_desc')}</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowCreate(true)}>{t('create_module_btn')}</button>
      </div>

      {/* Create Module Dialog */}
      {showCreate && (
        <div className="card" style={{ padding: 16, marginBottom: 16, border: '2px solid var(--primary)' }}>
          <h3 style={{ marginBottom: 8 }}>{t('create_module_title')}</h3>
          {!preview ? (
            <>
              <p style={{ fontSize: 13, color: 'var(--text-light)', marginBottom: 12 }}>
                {t('create_module_desc')}
              </p>
              <textarea
                className="field-input"
                value={createDesc}
                onChange={e => setCreateDesc(e.target.value)}
                placeholder={t('create_module_placeholder')}
                rows={3}
                style={{ width: '100%', marginBottom: 12 }}
              />
              {createResult && (
                <div style={{ padding: 8, marginBottom: 12, background: createResult.success ? 'var(--success-bg)' : 'var(--error-bg)', color: createResult.success ? 'var(--success-text)' : 'var(--error-text)', borderRadius: 4, fontSize: 13 }}>
                  {createResult.message}
                </div>
              )}
              <div style={{ display: 'flex', gap: 8 }}>
                <button className="btn btn-primary" onClick={handleGeneratePreview} disabled={creating || !createDesc.trim()}>
                  {creating ? t('ai_generating') : t('generate_preview')}
                </button>
                <button className="btn btn-ghost" onClick={resetCreateState}>{t('cancel')}</button>
              </div>
            </>
          ) : (
            <>
              <div style={{ marginBottom: 12 }}>
                <div style={{ fontSize: 15, fontWeight: 600, marginBottom: 4 }}>{preview.name}</div>
                <div style={{ fontSize: 13, color: 'var(--text-light)', marginBottom: 8 }}>{preview.description}</div>
                <div style={{ fontSize: 12, color: 'var(--text-light)' }}>{preview.objectCount} {t('objects')} &middot; {preview.relations?.length || 0} {t('relations')}</div>
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginBottom: 12, maxHeight: 320, overflowY: 'auto' }}>
                {preview.objects.map((obj) => (
                  <div key={obj.nameSingular} style={{ background: 'var(--bg)', border: '1px solid var(--border)', borderRadius: 6, padding: 10 }}>
                    <div style={{ fontWeight: 600, fontSize: 13, marginBottom: 4 }}>
                      {obj.labelPlural} <span style={{ fontWeight: 400, color: 'var(--text-light)', fontSize: 11 }}>({obj.fieldCount} {t('fields')})</span>
                    </div>
                    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                      {obj.fields.map((f) => (
                        <span key={f.name} style={{ fontSize: 11, padding: '2px 6px', borderRadius: 3, background: 'var(--neutral-bg)', color: 'var(--neutral-text)' }}>
                          {f.label} <span style={{ opacity: 0.6 }}>({f.type})</span>
                        </span>
                      ))}
                    </div>
                  </div>
                ))}
                {preview.relations.length > 0 && (
                  <div style={{ fontSize: 12, color: 'var(--text-light)', padding: '4px 0' }}>
                    <strong>{t('relations')}:</strong>{' '}
                    {preview.relations.map((r, i) => (
                      <span key={i}>{r.sourceObject}.{r.sourceField} → {r.targetObject}{i < preview.relations.length - 1 ? ', ' : ''}</span>
                    ))}
                  </div>
                )}
              </div>
              {createResult && (
                <div style={{ padding: 8, marginBottom: 12, background: createResult.success ? 'var(--success-bg)' : 'var(--error-bg)', color: createResult.success ? 'var(--success-text)' : 'var(--error-text)', borderRadius: 4, fontSize: 13 }}>
                  {createResult.message}
                </div>
              )}
              <div style={{ display: 'flex', gap: 8 }}>
                <button className="btn btn-primary" onClick={handleInstallFromPreview} disabled={installing}>
                  {installing ? t('installing') : t('install_module')}
                </button>
                <button className="btn btn-ghost" onClick={() => setPreview(null)}>{t('back')}</button>
                <button className="btn btn-ghost" onClick={resetCreateState}>{t('cancel')}</button>
              </div>
            </>
          )}
        </div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 16 }}>
        {mergedModules.map(mod => {
          const s = mod.status.toLowerCase()
          const isInstalled = s === 'installed' || s === 'active'
          const isDeactivated = s === 'deactivated' || s === 'inactive'
          const isLoading = actionLoading === mod.name
          const sb = SOURCE_BADGE[mod.source] || SOURCE_BADGE.user
          const moduleLabel = t(`module_${mod.name}`)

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
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 14 }}>
                      {moduleLabel !== `module_${mod.name}` ? moduleLabel : mod.name.charAt(0).toUpperCase() + mod.name.slice(1)}
                    </div>
                    <div style={{ fontSize: 12, color: 'var(--text-light)' }}>
                      {mod.objectCount} {t('module_objects')} &middot; v{mod.version}
                    </div>
                  </div>
                </div>
                <div style={{ display: 'flex', gap: 4 }}>
                  <span style={{ ...sb, padding: '2px 6px', borderRadius: 4, fontSize: 10, fontWeight: 500 }}>
                    {t(sb.label)}
                  </span>
                  <span style={{ ...statusBadge(mod.status), padding: '2px 6px', borderRadius: 4, fontSize: 10, fontWeight: 500 }}>
                    {statusLabel(mod.status)}
                  </span>
                </div>
              </div>
              <div style={{ fontSize: 12, color: 'var(--text-light)', flex: 1 }}>
                {mod.description || t('no_description')}
              </div>
              <div style={{ display: 'flex', gap: 6 }}>
                {!isInstalled && !isDeactivated && (
                  <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 16px' }} disabled={isLoading} onClick={() => handleInstall(mod.name)}>
                    {isLoading ? t('installing') : t('install_module')}
                  </button>
                )}
                {isInstalled && (
                  <button className="btn btn-ghost" style={{ fontSize: 12, padding: '6px 16px', color: 'var(--danger)' }} disabled={isLoading} onClick={() => handleDeactivate(mod.name)}>
                    {t('deactivate_module')}
                  </button>
                )}
                {isDeactivated && (
                  <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 16px' }} disabled={isLoading} onClick={() => handleReactivate(mod.name)}>
                    {t('reactivate_module')}
                  </button>
                )}
                {mod.source !== 'builtin' && isInstalled && (
                  <button className="btn btn-ghost" style={{ fontSize: 12, padding: '6px 16px', color: 'var(--danger)' }} disabled={isLoading} onClick={() => handleUninstall(mod.name)}>
                    {t('uninstall')}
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
