import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'

interface PermissionDef {
  key: string
  label: string
  category: string
}

interface RolePermission {
  role: string
  permission: string
  allowed: boolean
}

export default function SettingsRolesPage() {
  const { t } = useLocale()
  const [permDefs, setPermDefs] = useState<PermissionDef[]>([])
  const [roles, setRoles] = useState<string[]>([])
  const [permissions, setPermissions] = useState<RolePermission[]>([])
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState<string | null>(null)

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

  const fetchData = useCallback(async () => {
    try {
      const [defsRes, permsRes] = await Promise.all([
        metaFetch('{ permissionDefinitions { key label category } roles }'),
        metaFetch('{ rolePermissions { role permission allowed } }'),
      ])
      setPermDefs(defsRes?.data?.permissionDefinitions || [])
      setRoles(defsRes?.data?.roles || [])
      setPermissions(permsRes?.data?.rolePermissions || [])
    } catch { /* ignore */ }
    setLoading(false)
  }, [metaFetch])

  useEffect(() => { fetchData() }, [fetchData])

  const isAllowed = (role: string, perm: string): boolean => {
    const entry = permissions.find(p => p.role === role && p.permission === perm)
    return entry?.allowed ?? false
  }

  const handleToggle = async (role: string, perm: string, current: boolean) => {
    const key = `${role}:${perm}`
    setSaving(key)
    try {
      await metaFetch('mutation { updateRolePermission }', { role, permission: perm, allowed: !current })
      setPermissions(prev =>
        prev.map(p => p.role === role && p.permission === perm ? { ...p, allowed: !current } : p)
      )
    } catch { /* ignore */ }
    setSaving(null)
  }

  // Group permissions by category
  const categories = [...new Set(permDefs.map(p => p.category))]

  const roleLabel = (role: string) => {
    const keys: Record<string, string> = {
      admin: 'role_admin', editor: 'role_editor', member: 'role_member', viewer: 'role_viewer',
    }
    return keys[role] ? t(keys[role]) : role
  }

  const roleBadgeStyle = (role: string) => {
    const styles: Record<string, { bg: string; text: string }> = {
      admin: { bg: 'var(--info-bg)', text: 'var(--info-text)' },
      editor: { bg: 'var(--purple-bg)', text: 'var(--purple-text)' },
      member: { bg: 'var(--primary-light)', text: 'var(--primary)' },
      viewer: { bg: 'var(--neutral-bg)', text: 'var(--neutral-text)' },
    }
    return styles[role] || styles.member
  }

  if (loading) return <div style={{ color: 'var(--text-light)', fontSize: 13 }}>{t('loading')}</div>

  return (
    <div>
      <div style={{ marginBottom: 16 }}>
        <h2 style={{ fontSize: 20, fontWeight: 600, margin: 0 }}>{t('roles_permissions') || 'Roles & Permissions'}</h2>
        <p style={{ color: 'var(--text-light)', fontSize: 13, margin: '4px 0 0' }}>
          {t('roles_permissions_desc') || 'Configure what each role can do in this workspace. Owner role always has full access.'}
        </p>
      </div>

      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
          <thead>
            <tr style={{ borderBottom: '2px solid var(--border)' }}>
              <th style={{ padding: '8px 12px', textAlign: 'left', color: 'var(--text-light)', fontWeight: 500, minWidth: 200 }}>
                {t('permission')}
              </th>
              {roles.map(role => (
                <th key={role} style={{ padding: '8px 12px', textAlign: 'center', minWidth: 80 }}>
                  <span style={{
                    ...roleBadgeStyle(role),
                    padding: '3px 10px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                  }}>
                    {roleLabel(role)}
                  </span>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {categories.map(cat => (
              <>
                <tr key={`cat-${cat}`}>
                  <td colSpan={roles.length + 1} style={{
                    padding: '10px 12px 4px', fontWeight: 600, fontSize: 12,
                    color: 'var(--text-light)', textTransform: 'uppercase', letterSpacing: '0.5px',
                  }}>
                    {cat}
                  </td>
                </tr>
                {permDefs.filter(p => p.category === cat).map(perm => (
                  <tr key={perm.key} style={{ borderBottom: '1px solid var(--border)' }}>
                    <td style={{ padding: '6px 12px', paddingLeft: 24 }}>
                      {perm.label}
                    </td>
                    {roles.map(role => {
                      const allowed = isAllowed(role, perm.key)
                      const key = `${role}:${perm.key}`
                      const isSaving = saving === key
                      return (
                        <td key={role} style={{ padding: '6px 12px', textAlign: 'center' }}>
                          <label style={{ cursor: 'pointer', display: 'inline-flex', alignItems: 'center' }}>
                            <input
                              type="checkbox"
                              checked={allowed}
                              onChange={() => handleToggle(role, perm.key, allowed)}
                              disabled={isSaving}
                              style={{
                                width: 16, height: 16, cursor: 'pointer',
                                accentColor: 'var(--primary)',
                                opacity: isSaving ? 0.5 : 1,
                              }}
                            />
                          </label>
                        </td>
                      )
                    })}
                  </tr>
                ))}
              </>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
