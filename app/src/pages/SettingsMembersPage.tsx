import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'

interface Member {
  id: string
  name: string
  email: string
  role: string
  status: string
  createdAt?: string
  avatarUrl?: string
}

export default function SettingsMembersPage() {
  const { t } = useLocale()
  const [members, setMembers] = useState<Member[]>([])
  const [loading, setLoading] = useState(true)
  const [showInvite, setShowInvite] = useState(false)
  const [inviteEmail, setInviteEmail] = useState('')
  const [inviteRole, setInviteRole] = useState('member')
  const [sending, setSending] = useState(false)

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

  const getToken = (): string => {
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return ''
    try { return JSON.parse(tokens).accessToken?.token || '' } catch { return '' }
  }

  const apiFetch = useCallback(async (query: string, variables?: Record<string, unknown>) => {
    const token = getToken()
    const res = await fetch(`${API_URL}/graphql`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query, variables }),
    })
    return res.json()
  }, [API_URL])

  const fetchMembers = useCallback(async () => {
    try {
      const data = await apiFetch('{ listWorkspaceMembers { id email role locale avatarUrl createdAt updatedAt name { firstName lastName } } }')
      const raw = data?.data?.listWorkspaceMembers || []
      const mems: Member[] = raw.map((m: Record<string, unknown>) => {
        const nameObj = m.name as { firstName?: string; lastName?: string } | null
        const fullName = nameObj
          ? [nameObj.firstName, nameObj.lastName].filter(Boolean).join(' ')
          : ''
        return {
          id: m.id as string,
          name: fullName,
          email: m.email as string,
          role: (m.role as string) || 'member',
          status: 'ACTIVE',
          createdAt: m.createdAt as string | undefined,
          avatarUrl: m.avatarUrl as string | undefined,
        }
      })
      setMembers(mems)
    } catch { /* ignore */ }
    setLoading(false)
  }, [apiFetch])

  useEffect(() => { fetchMembers() }, [fetchMembers])

  const handleInvite = async () => {
    if (!inviteEmail) return
    setSending(true)
    try {
      await apiFetch(
        'mutation($input: InviteMemberInput!) { inviteWorkspaceMember(input: $input) { success } }',
        { input: { email: inviteEmail, role: inviteRole } }
      )
      setShowInvite(false)
      setInviteEmail('')
      setInviteRole('member')
      await fetchMembers()
    } catch { /* ignore */ }
    setSending(false)
  }

  const handleRemove = async (memberId: string, role: string) => {
    if (role === 'owner') {
      alert(t('cannot_remove_owner'))
      return
    }
    if (!confirm(t('confirm_remove_member'))) return
    try {
      await apiFetch(
        'mutation($id: ID!) { removeWorkspaceMember(id: $id) { success } }',
        { id: memberId }
      )
      await fetchMembers()
    } catch { /* ignore */ }
  }

  const handleRoleChange = async (memberId: string, newRole: string) => {
    try {
      await apiFetch(
        'mutation($id: ID!, $role: String!) { updateWorkspaceMemberRole(id: $id, role: $role) { success } }',
        { id: memberId, role: newRole }
      )
      await fetchMembers()
    } catch { /* ignore */ }
  }

  const roleBadge = (role: string) => {
    const r = (role || 'member').toLowerCase()
    if (r === 'owner') return { background: 'var(--purple-bg)', color: 'var(--purple-text)' }
    if (r === 'admin') return { background: 'var(--info-bg)', color: 'var(--info-text)' }
    return { background: 'var(--primary-light)', color: 'var(--primary)' }
  }

  const roleLabel = (role: string) => {
    const r = (role || 'member').toLowerCase()
    const key = `role_${r}` as string
    return t(key) || role || t('role_member')
  }

  const formatDate = (dateStr?: string) => {
    if (!dateStr) return '-'
    try {
      return new Date(dateStr).toLocaleDateString()
    } catch {
      return dateStr
    }
  }

  const getInitials = (name: string) => {
    if (!name) return '?'
    return name.split(' ').map(w => w[0]).join('').toUpperCase().slice(0, 2)
  }

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16, flexWrap: 'wrap', gap: 8 }}>
        <div>
          <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 4 }}>{t('members_title')}</h2>
          <p style={{ color: 'var(--text-light)', fontSize: 13, margin: 0 }}>{t('team_members_desc')}</p>
        </div>
        <button className="btn btn-primary" style={{ fontSize: 12 }} onClick={() => setShowInvite(true)}>
          {t('invite_member')}
        </button>
      </div>

      {loading ? (
        <div style={{ color: 'var(--text-light)', fontSize: 13 }}>{t('loading_members')}</div>
      ) : members.length === 0 ? (
        <div style={{ color: 'var(--text-light)', fontSize: 13 }}>{t('no_members_found')}</div>
      ) : (
        <div style={{ overflowX: 'auto', WebkitOverflowScrolling: 'touch' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, minWidth: 600 }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--border)', textAlign: 'left' }}>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('name_col')}</th>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('email_col')}</th>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('role_col')}</th>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('status_col')}</th>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('join_date')}</th>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}></th>
            </tr>
          </thead>
          <tbody>
            {members.map(m => {
              const isOwner = (m.role || '').toLowerCase() === 'owner'
              return (
                <tr key={m.id} style={{ borderBottom: '1px solid var(--border)' }}>
                  <td style={{ padding: '8px 12px' }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      {m.avatarUrl ? (
                        <img
                          src={m.avatarUrl}
                          alt={m.name}
                          style={{ width: 28, height: 28, borderRadius: '50%', objectFit: 'cover' }}
                        />
                      ) : (
                        <div style={{
                          width: 28, height: 28, borderRadius: '50%',
                          background: 'var(--primary-light)', color: 'var(--primary)',
                          display: 'flex', alignItems: 'center', justifyContent: 'center',
                          fontSize: 11, fontWeight: 600,
                        }}>
                          {getInitials(m.name)}
                        </div>
                      )}
                      <span>{m.name || '-'}</span>
                    </div>
                  </td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-light)' }}>{m.email || '-'}</td>
                  <td style={{ padding: '8px 12px' }}>
                    {isOwner ? (
                      <span style={{ ...roleBadge(m.role), padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>
                        {roleLabel(m.role)}
                      </span>
                    ) : (
                      <select
                        value={(m.role || 'member').toLowerCase()}
                        onChange={e => handleRoleChange(m.id, e.target.value)}
                        style={{
                          background: 'var(--bg-input)', border: '1px solid var(--border)',
                          borderRadius: 4, padding: '2px 6px', fontSize: 11,
                          color: 'var(--text)', cursor: 'pointer',
                        }}
                      >
                        <option value="admin">{t('role_admin')}</option>
                        <option value="editor">{t('role_editor')}</option>
                        <option value="member">{t('role_member')}</option>
                        <option value="viewer">{t('role_viewer')}</option>
                      </select>
                    )}
                  </td>
                  <td style={{ padding: '8px 12px' }}>
                    <span style={{
                      background: m.status === 'ACTIVE' ? 'var(--success-bg)' : 'var(--warning-bg)',
                      color: m.status === 'ACTIVE' ? 'var(--success-text)' : 'var(--warning-text)',
                      padding: '2px 8px', borderRadius: 4, fontSize: 11,
                    }}>
                      {m.status === 'ACTIVE' ? m.status : t('pending')}
                    </span>
                  </td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-light)', fontSize: 12 }}>
                    {formatDate(m.createdAt)}
                  </td>
                  <td style={{ padding: '8px 12px' }}>
                    {!isOwner && (
                      <button
                        className="btn btn-ghost"
                        style={{ fontSize: 11, padding: '2px 8px', color: 'var(--danger)' }}
                        onClick={() => handleRemove(m.id, m.role)}
                      >
                        {t('remove_member')}
                      </button>
                    )}
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
        </div>
      )}

      {showInvite && (
        <div className="modal-overlay" onClick={() => setShowInvite(false)}>
          <div className="modal" onClick={e => e.stopPropagation()}>
            <h3>{t('invite_member')}</h3>
            <p style={{ color: 'var(--text-light)', fontSize: 13, marginBottom: 16 }}>{t('invite_member_desc')}</p>
            <input
              type="email"
              placeholder={t('enter_email')}
              value={inviteEmail}
              onChange={e => setInviteEmail(e.target.value)}
              style={{
                width: '100%', padding: '8px 12px', fontSize: 13,
                border: '1px solid var(--border)', borderRadius: 6,
                background: 'var(--bg-input)', color: 'var(--text)',
                marginBottom: 12, boxSizing: 'border-box',
              }}
            />
            <select
              value={inviteRole}
              onChange={e => setInviteRole(e.target.value)}
              style={{
                width: '100%', padding: '8px 12px', fontSize: 13,
                border: '1px solid var(--border)', borderRadius: 6,
                background: 'var(--bg-input)', color: 'var(--text)',
                marginBottom: 16, boxSizing: 'border-box',
              }}
            >
              <option value="member">{t('role_member')}</option>
              <option value="editor">{t('role_editor')}</option>
              <option value="admin">{t('role_admin')}</option>
              <option value="viewer">{t('role_viewer')}</option>
            </select>
            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
              <button className="btn btn-ghost" onClick={() => setShowInvite(false)}>{t('cancel')}</button>
              <button className="btn btn-primary" onClick={handleInvite} disabled={sending}>
                {sending ? t('sending') : t('send_invite')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
