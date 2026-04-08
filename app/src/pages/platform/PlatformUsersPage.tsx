import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../../hooks/useLocale'
import { getValidToken } from '../../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

interface User {
  id: string
  email: string
  firstName: string | null
  lastName: string | null
  isDisabled: boolean
  isPlatformAdmin: boolean
  workspaceCount: number
  createdAt: string
}

interface UserDetail {
  id: string
  email: string
  firstName: string | null
  lastName: string | null
  isDisabled: boolean
  isPlatformAdmin: boolean
  isEmailVerified: boolean
  createdAt: string
  workspaces: { workspaceId: string; workspaceName: string; role: string; joinedAt: string }[]
}

export default function PlatformUsersPage() {
  const { t } = useLocale()
  const [users, setUsers] = useState<User[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [loading, setLoading] = useState(true)
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [detail, setDetail] = useState<UserDetail | null>(null)

  const limit = 20

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const token = await getValidToken()
      const params = new URLSearchParams({ page: String(page), limit: String(limit) })
      if (search) params.set('search', search)
      if (statusFilter) params.set('status', statusFilter)
      const res = await fetch(`${API_URL}/platform/api/users?${params}`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      const data = await res.json()
      setUsers(data.users || [])
      setTotal(data.total || 0)
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }, [page, search, statusFilter])

  useEffect(() => { load() }, [load])

  const [searchInput, setSearchInput] = useState('')
  useEffect(() => {
    const timer = setTimeout(() => { setSearch(searchInput); setPage(1) }, 300)
    return () => clearTimeout(timer)
  }, [searchInput])

  const loadDetail = async (id: string) => {
    if (expandedId === id) { setExpandedId(null); return }
    setExpandedId(id)
    try {
      const token = await getValidToken()
      const res = await fetch(`${API_URL}/platform/api/users/${id}`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      setDetail(await res.json())
    } catch {
      setDetail(null)
    }
  }

  const updateStatus = async (id: string, isDisabled: boolean) => {
    const msg = isDisabled ? t('confirm_disable') : t('confirm_enable')
    if (!confirm(msg)) return
    try {
      const token = await getValidToken()
      const res = await fetch(`${API_URL}/platform/api/users/${id}/status`, {
        method: 'PATCH',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ isDisabled }),
      })
      if (!res.ok) {
        const err = await res.json()
        alert(err.error || 'Failed')
        return
      }
      load()
    } catch {
      // ignore
    }
  }

  const toggleAdmin = async (id: string, isPlatformAdmin: boolean) => {
    const msg = isPlatformAdmin ? t('confirm_promote') : t('confirm_demote')
    if (!confirm(msg)) return
    try {
      const token = await getValidToken()
      const res = await fetch(`${API_URL}/platform/api/users/${id}/admin`, {
        method: 'PATCH',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ isPlatformAdmin }),
      })
      if (!res.ok) {
        const err = await res.json()
        alert(err.error || 'Failed')
        return
      }
      load()
    } catch {
      // ignore
    }
  }

  const totalPages = Math.ceil(total / limit)

  return (
    <div>
      <h1 className="platform-page-title">{t('users')}</h1>
      <div className="platform-toolbar">
        <input
          className="platform-search"
          placeholder={t('search_users')}
          value={searchInput}
          onChange={e => setSearchInput(e.target.value)}
        />
        <select className="platform-filter" value={statusFilter} onChange={e => { setStatusFilter(e.target.value); setPage(1) }}>
          <option value="">{t('all_statuses')}</option>
          <option value="enabled">{t('enabled')}</option>
          <option value="disabled">{t('disabled')}</option>
        </select>
      </div>

      {loading ? (
        <div className="platform-loading">{t('loading')}</div>
      ) : users.length === 0 ? (
        <div className="platform-empty">{t('no_users')}</div>
      ) : (
        <>
          <div className="platform-table-wrap">
          <table className="platform-table">
            <thead>
              <tr>
                <th>{t('email')}</th>
                <th>{t('workspace_name')}</th>
                <th>{t('workspaces')}</th>
                <th>{t('role')}</th>
                <th>{t('status')}</th>
                <th>{t('created_at')}</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {users.map(user => (
                <>
                  <tr key={user.id} className="clickable" onClick={() => loadDetail(user.id)}>
                    <td style={{ fontWeight: 500 }}>{user.email}</td>
                    <td>{[user.firstName, user.lastName].filter(Boolean).join(' ') || '—'}</td>
                    <td>{user.workspaceCount}</td>
                    <td>{user.isPlatformAdmin && <span className="platform-badge admin">{t('admin_badge')}</span>}</td>
                    <td>
                      <span className={`platform-badge ${user.isDisabled ? 'disabled' : 'enabled'}`}>
                        {t(user.isDisabled ? 'disabled' : 'enabled')}
                      </span>
                    </td>
                    <td>{new Date(user.createdAt).toLocaleDateString()}</td>
                    <td>
                      <div style={{ display: 'flex', gap: 6 }}>
                      {user.isDisabled ? (
                        <button className="platform-btn primary" onClick={e => { e.stopPropagation(); updateStatus(user.id, false) }}>{t('enable')}</button>
                      ) : (
                        <button className="platform-btn danger" onClick={e => { e.stopPropagation(); updateStatus(user.id, true) }}>{t('disable')}</button>
                      )}
                      {user.isPlatformAdmin ? (
                        <button className="platform-btn secondary" onClick={e => { e.stopPropagation(); toggleAdmin(user.id, false) }}>{t('demote_admin')}</button>
                      ) : (
                        <button className="platform-btn secondary" onClick={e => { e.stopPropagation(); toggleAdmin(user.id, true) }}>{t('promote_admin')}</button>
                      )}
                      </div>
                    </td>
                  </tr>
                  {expandedId === user.id && detail && (
                    <tr key={user.id + '-detail'}>
                      <td colSpan={7}>
                        <div className="platform-detail-panel">
                          <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 8 }}>{t('user_workspaces')}</div>
                          {detail.workspaces.length === 0 ? (
                            <div style={{ color: 'var(--text-light)', fontSize: 13 }}>—</div>
                          ) : (
                            <table className="platform-table" style={{ marginBottom: 0 }}>
                              <thead>
                                <tr>
                                  <th>{t('workspace_name')}</th>
                                  <th>{t('role')}</th>
                                  <th>{t('joined')}</th>
                                </tr>
                              </thead>
                              <tbody>
                                {detail.workspaces.map(ws => (
                                  <tr key={ws.workspaceId}>
                                    <td>{ws.workspaceName}</td>
                                    <td>{ws.role}</td>
                                    <td>{new Date(ws.joinedAt).toLocaleDateString()}</td>
                                  </tr>
                                ))}
                              </tbody>
                            </table>
                          )}
                        </div>
                      </td>
                    </tr>
                  )}
                </>
              ))}
            </tbody>
          </table>
          </div>
          <div className="platform-pagination">
            <span>{total} {t('users')}</span>
            <div style={{ display: 'flex', gap: 8 }}>
              <button disabled={page <= 1} onClick={() => setPage(p => p - 1)}>←</button>
              <span>{page} / {totalPages || 1}</span>
              <button disabled={page >= totalPages} onClick={() => setPage(p => p + 1)}>→</button>
            </div>
          </div>
        </>
      )}
    </div>
  )
}
