import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'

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

interface Workspace {
  id: string
  displayName: string
  role: string
}

export default function SettingsWorkspacesPage() {
  const { t } = useLocale()

  const [workspaces, setWorkspaces] = useState<Workspace[]>([])
  const [currentWsId, setCurrentWsId] = useState('')
  const [loading, setLoading] = useState(true)
  const [msg, setMsg] = useState('')
  const [error, setError] = useState('')

  // Create workspace modal
  const [showCreate, setShowCreate] = useState(false)
  const [newWsName, setNewWsName] = useState('')
  const [creating, setCreating] = useState(false)

  const fetchWorkspaces = useCallback(async () => {
    try {
      const [wsRes, curRes] = await Promise.all([
        gqlFetch('{ listUserWorkspaces { id displayName role } }'),
        gqlFetch('{ currentWorkspace { id } }'),
      ])
      setWorkspaces(wsRes?.data?.listUserWorkspaces || [])
      setCurrentWsId(curRes?.data?.currentWorkspace?.id || '')
    } catch { /* ignore */ }
    setLoading(false)
  }, [])

  useEffect(() => { fetchWorkspaces() }, [fetchWorkspaces])

  const handleSwitch = async (wsId: string) => {
    try {
      const res = await gqlFetch(
        'mutation($workspaceId: String!) { switchWorkspace(workspaceId: $workspaceId) { loginToken { token } } }',
        { workspaceId: wsId },
      )
      const loginToken = res?.data?.switchWorkspace?.loginToken?.token
      if (!loginToken) return

      const tokenRes = await gqlFetch(
        'mutation($loginToken: String!) { getAccessTokensFromLoginToken(loginToken: $loginToken) { tokens { accessToken { token expiresAt } refreshToken { token } } } }',
        { loginToken },
      )
      const newTokens = tokenRes?.data?.getAccessTokensFromLoginToken?.tokens
      if (newTokens) {
        localStorage.setItem('bpms_tokens', JSON.stringify(newTokens))
        window.location.href = '/crm'
      }
    } catch { /* ignore */ }
  }

  const handleLeave = async (wsId: string) => {
    if (!window.confirm(t('confirm_leave_workspace'))) return
    setMsg('')
    setError('')
    try {
      const res = await gqlFetch(
        'mutation($workspaceId: String!) { leaveWorkspace(workspaceId: $workspaceId) { success } }',
        { workspaceId: wsId },
      )
      if (res?.errors) {
        setError(res.errors[0]?.message || t('save_failed'))
      } else {
        setMsg(t('workspace_left'))
        setTimeout(() => setMsg(''), 3000)
        if (wsId === currentWsId) {
          // Switch to another workspace
          const remaining = workspaces.filter(w => w.id !== wsId)
          if (remaining.length > 0) {
            handleSwitch(remaining[0].id)
          } else {
            localStorage.removeItem('bpms_tokens')
            window.location.href = '/login'
          }
        } else {
          fetchWorkspaces()
        }
      }
    } catch {
      setError(t('save_failed'))
    }
  }

  const handleCreate = async () => {
    if (!newWsName.trim()) return
    setCreating(true)
    setError('')
    try {
      const res = await gqlFetch(
        'mutation($name: String!) { createWorkspace(name: $name) { loginToken { token } } }',
        { name: newWsName.trim() },
      )
      if (res?.errors) {
        setError(res.errors[0]?.message || t('save_failed'))
        setCreating(false)
        return
      }
      const loginToken = res?.data?.createWorkspace?.loginToken?.token
      if (loginToken) {
        const tokenRes = await gqlFetch(
          'mutation($loginToken: String!) { getAccessTokensFromLoginToken(loginToken: $loginToken) { tokens { accessToken { token expiresAt } refreshToken { token } } } }',
          { loginToken },
        )
        const newTokens = tokenRes?.data?.getAccessTokensFromLoginToken?.tokens
        if (newTokens) {
          localStorage.setItem('bpms_tokens', JSON.stringify(newTokens))
          setMsg(t('workspace_created'))
          setTimeout(() => { window.location.href = '/crm' }, 500)
          return
        }
      }
      setShowCreate(false)
      setNewWsName('')
      fetchWorkspaces()
    } catch {
      setError(t('save_failed'))
    } finally {
      setCreating(false)
    }
  }

  if (loading) return <div style={{ padding: 24, color: 'var(--text-light)' }}>{t('loading')}</div>

  return (
    <div>
      <div className="settings-section">
        <h2>{t('workspaces_title')}</h2>
        <p>{t('workspaces_desc')}</p>
      </div>

      <div style={{ marginBottom: 16 }}>
        <button className="btn btn-primary btn-sm" onClick={() => setShowCreate(true)}>
          {t('create_workspace')}
        </button>
      </div>

      {msg && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--success-bg)', color: 'var(--success-text)', fontSize: 13 }}>{msg}</div>}
      {error && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--error-bg)', color: 'var(--error-text)', fontSize: 13 }}>{error}</div>}

      {workspaces.length === 0 ? (
        <div style={{ padding: 24, color: 'var(--text-light)', textAlign: 'center' }}>{t('no_workspaces')}</div>
      ) : (
        <div>
          {workspaces.map(ws => {
            const isCurrent = ws.id === currentWsId
            const isOwnerOrAdmin = ws.role === 'owner' || ws.role === 'super_admin'
            return (
              <div key={ws.id} className="ws-list-row">
                <span style={{ flex: 1, fontSize: 14, color: 'var(--text)', fontWeight: 500 }}>{ws.displayName}</span>
                <span className="ws-role-badge">{ws.role}</span>
                {isCurrent ? (
                  <span className="ws-current-badge">{t('current_workspace_label')}</span>
                ) : (
                  <button className="btn btn-ghost btn-sm" onClick={() => handleSwitch(ws.id)}>
                    {t('switch_workspace')}
                  </button>
                )}
                <button
                  className="btn btn-ghost btn-sm"
                  onClick={() => handleLeave(ws.id)}
                  disabled={isOwnerOrAdmin}
                  title={isOwnerOrAdmin ? t('cannot_leave_only_admin') : ''}
                  style={{ color: isOwnerOrAdmin ? 'var(--text-light)' : 'var(--danger)' }}
                >
                  {t('leave_workspace')}
                </button>
              </div>
            )
          })}
        </div>
      )}

      {/* Create workspace modal */}
      {showCreate && (
        <div className="approval-dialog-overlay" onClick={() => setShowCreate(false)}>
          <div className="approval-dialog" onClick={e => e.stopPropagation()}>
            <h3 style={{ fontSize: 16, fontWeight: 600, marginBottom: 16, color: 'var(--text-heading)' }}>{t('create_workspace')}</h3>
            <div className="settings-field">
              <label>{t('workspace_name_field')}</label>
              <input
                value={newWsName}
                onChange={e => setNewWsName(e.target.value)}
                autoFocus
                onKeyDown={e => { if (e.key === 'Enter') handleCreate() }}
              />
            </div>
            <div style={{ display: 'flex', gap: 8, marginTop: 16, justifyContent: 'flex-end' }}>
              <button className="btn btn-ghost btn-sm" onClick={() => setShowCreate(false)}>{t('cancel')}</button>
              <button className="btn btn-primary btn-sm" onClick={handleCreate} disabled={creating || !newWsName.trim()}>
                {creating ? t('loading') : t('create')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
