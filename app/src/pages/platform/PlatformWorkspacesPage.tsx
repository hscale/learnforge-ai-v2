import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../../hooks/useLocale'
import { getValidToken } from '../../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

interface Workspace {
  id: string
  displayName: string
  subdomain: string | null
  status: string
  ownerEmail: string
  memberCount: number
  moduleCount: number
  createdAt: string
}

interface WorkspaceDetail {
  id: string
  displayName: string
  subdomain: string | null
  status: string
  logo: string | null
  timezone: string
  defaultCurrency: string
  createdAt: string
  owner: { id: string; email: string; firstName: string | null; lastName: string | null } | null
  memberCount: number
  modules: string[]
  storageUsedBytes: number
}

export default function PlatformWorkspacesPage() {
  const { t } = useLocale()
  const [workspaces, setWorkspaces] = useState<Workspace[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [loading, setLoading] = useState(true)
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [detail, setDetail] = useState<WorkspaceDetail | null>(null)

  const limit = 20

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const token = await getValidToken()
      const params = new URLSearchParams({ page: String(page), limit: String(limit) })
      if (search) params.set('search', search)
      if (statusFilter) params.set('status', statusFilter)
      const res = await fetch(`${API_URL}/platform/api/workspaces?${params}`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      const data = await res.json()
      setWorkspaces(data.workspaces || [])
      setTotal(data.total || 0)
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }, [page, search, statusFilter])

  useEffect(() => { load() }, [load])

  // Debounced search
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
      const res = await fetch(`${API_URL}/platform/api/workspaces/${id}`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      setDetail(await res.json())
    } catch {
      setDetail(null)
    }
  }

  const updateStatus = async (id: string, status: string) => {
    const msg = status === 'suspended' ? t('confirm_suspend') : t('confirm_activate')
    if (!confirm(msg)) return
    try {
      const token = await getValidToken()
      await fetch(`${API_URL}/platform/api/workspaces/${id}/status`, {
        method: 'PATCH',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ status }),
      })
      load()
      if (detail && detail.id === id) setDetail({ ...detail, status })
    } catch {
      // ignore
    }
  }

  const totalPages = Math.ceil(total / limit)

  return (
    <div>
      <h1 className="platform-page-title">{t('workspaces')}</h1>
      <div className="platform-toolbar">
        <input
          className="platform-search"
          placeholder={t('search_workspaces')}
          value={searchInput}
          onChange={e => setSearchInput(e.target.value)}
        />
        <select className="platform-filter" value={statusFilter} onChange={e => { setStatusFilter(e.target.value); setPage(1) }}>
          <option value="">{t('all_statuses')}</option>
          <option value="active">{t('active')}</option>
          <option value="suspended">{t('suspended')}</option>
        </select>
      </div>

      {loading ? (
        <div className="platform-loading">{t('loading')}</div>
      ) : workspaces.length === 0 ? (
        <div className="platform-empty">{t('no_workspaces')}</div>
      ) : (
        <>
          <div className="platform-table-wrap">
          <table className="platform-table">
            <thead>
              <tr>
                <th>{t('workspace_name')}</th>
                <th>{t('owner')}</th>
                <th>{t('member_count')}</th>
                <th>{t('module_count')}</th>
                <th>{t('status')}</th>
                <th>{t('created_at')}</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {workspaces.map(ws => (
                <>
                  <tr key={ws.id} className="clickable" onClick={() => loadDetail(ws.id)}>
                    <td style={{ fontWeight: 500 }}>{ws.displayName}</td>
                    <td>{ws.ownerEmail}</td>
                    <td>{ws.memberCount}</td>
                    <td>{ws.moduleCount}</td>
                    <td><span className={`platform-badge ${ws.status}`}>{t(ws.status)}</span></td>
                    <td>{new Date(ws.createdAt).toLocaleDateString()}</td>
                    <td>
                      {ws.status === 'active' ? (
                        <button className="platform-btn danger" onClick={e => { e.stopPropagation(); updateStatus(ws.id, 'suspended') }}>{t('suspend')}</button>
                      ) : (
                        <button className="platform-btn primary" onClick={e => { e.stopPropagation(); updateStatus(ws.id, 'active') }}>{t('activate')}</button>
                      )}
                    </td>
                  </tr>
                  {expandedId === ws.id && detail && (
                    <tr key={ws.id + '-detail'}>
                      <td colSpan={7}>
                        <div className="platform-detail-panel">
                          <div className="platform-detail-row">
                            <span className="platform-detail-label">{t('owner')}</span>
                            <span className="platform-detail-value">{detail.owner ? `${detail.owner.firstName || ''} ${detail.owner.lastName || ''} (${detail.owner.email})` : '—'}</span>
                          </div>
                          <div className="platform-detail-row">
                            <span className="platform-detail-label">{t('member_count')}</span>
                            <span className="platform-detail-value">{detail.memberCount}</span>
                          </div>
                          <div className="platform-detail-row">
                            <span className="platform-detail-label">{t('workspace_modules')}</span>
                            <span className="platform-detail-value">{detail.modules.length > 0 ? detail.modules.join(', ') : '—'}</span>
                          </div>
                          <div className="platform-detail-row">
                            <span className="platform-detail-label">{t('storage_used')}</span>
                            <span className="platform-detail-value">{(detail.storageUsedBytes / (1024 * 1024)).toFixed(1)} MB</span>
                          </div>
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
            <span>{total} {t('workspaces')}</span>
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
