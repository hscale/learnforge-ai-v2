import { useState, useEffect } from 'react'
import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuth } from './hooks/useAuth'
import { useLocale } from './hooks/useLocale'
import LoginPage from './pages/LoginPage'
import SignupPage from './pages/SignupPage'
import CrmDashboard from './pages/CrmDashboard'
import RecordListPage from './pages/RecordListPage'
import RecordDetailPage from './pages/RecordDetailPage'
import DataModelPage from './pages/DataModelPage'
import DataModelDetailPage from './pages/DataModelDetailPage'
import WorkflowListPage from './pages/WorkflowListPage'
import WorkflowEditorPage from './pages/WorkflowEditorPage'
import CommandPalette from './components/CommandPalette'
import Layout from './components/Layout'
import SettingsLayout from './components/SettingsLayout'

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuth()
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

function GuestRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuth()
  if (isAuthenticated) return <Navigate to="/crm" replace />
  return <>{children}</>
}

function SettingsProfilePage() {
  const { user } = useAuth()
  const { t } = useLocale()
  return (
    <div style={{ maxWidth: 500 }}>
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>{t('profile_title')}</h2>
      <p style={{ color: 'var(--text-light)', fontSize: 13, marginBottom: 20 }}>{t('profile_description')}</p>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('first_name_label')}</div>
          <div className="settings-field-value">{user?.firstName || '—'}</div>
        </div>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('last_name_label')}</div>
          <div className="settings-field-value">{user?.lastName || '—'}</div>
        </div>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('email_label')}</div>
          <div className="settings-field-value">{user?.email || '—'}</div>
        </div>
      </div>
    </div>
  )
}

function SettingsGeneralPage() {
  const { user } = useAuth()
  const { t } = useLocale()
  const [wsName, setWsName] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return }
    fetch(`${API_URL}/graphql`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ currentWorkspace { id displayName } }' }),
    })
      .then(r => r.json())
      .then(d => { setWsName(d?.data?.currentWorkspace?.displayName || ''); setLoading(false) })
      .catch(() => setLoading(false))
  }, [])

  return (
    <div style={{ maxWidth: 500 }}>
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>{t('general_title')}</h2>
      <p style={{ color: 'var(--text-light)', fontSize: 13, marginBottom: 20 }}>{t('workspace_info')}</p>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('workspace_name_label')}</div>
          <div className="settings-field-value">{loading ? t('loading') : wsName || '—'}</div>
        </div>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>{t('user_label')}</div>
          <div className="settings-field-value">{user?.email || '—'}</div>
        </div>
      </div>
    </div>
  )
}

function SettingsMembersPage() {
  const { t } = useLocale()
  const [members, setMembers] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return }
    fetch(`${API_URL}/graphql`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ member { edges { node { id name email role status } } } }' }),
    })
      .then(r => r.json())
      .then(d => {
        const edges = d?.data?.member?.edges || []
        setMembers(edges.map((e: any) => e.node))
        // If response is a single object (not edges), handle that too
        if (!edges.length && d?.data?.member?.id) {
          setMembers([d.data.member])
        }
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [])

  return (
    <div>
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>{t('members_title')}</h2>
      <p style={{ color: 'var(--text-light)', fontSize: 13, marginBottom: 20 }}>{t('team_members_desc')}</p>
      {loading ? (
        <div style={{ color: 'var(--text-light)', fontSize: 13 }}>{t('loading_members')}</div>
      ) : members.length === 0 ? (
        <div style={{ color: 'var(--text-light)', fontSize: 13 }}>{t('no_members_found')}</div>
      ) : (
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--border)', textAlign: 'left' }}>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('name_col')}</th>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('email_col')}</th>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('role_col')}</th>
              <th style={{ padding: '8px 12px', color: 'var(--text-light)', fontWeight: 500 }}>{t('status_col')}</th>
            </tr>
          </thead>
          <tbody>
            {members.map(m => (
              <tr key={m.id} style={{ borderBottom: '1px solid var(--border)' }}>
                <td style={{ padding: '8px 12px' }}>{m.name || '—'}</td>
                <td style={{ padding: '8px 12px', color: 'var(--text-light)' }}>{m.email || '—'}</td>
                <td style={{ padding: '8px 12px' }}>
                  <span style={{ background: 'var(--primary-light)', color: 'var(--primary)', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{m.role || 'member'}</span>
                </td>
                <td style={{ padding: '8px 12px' }}>
                  <span style={{ background: m.status === 'ACTIVE' ? 'var(--success-bg)' : 'var(--neutral-bg)', color: m.status === 'ACTIVE' ? 'var(--success-text)' : 'var(--neutral-text)', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{m.status || '—'}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}

function SettingsApisPage() {
  const { t } = useLocale()
  return (
    <div>
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>{t('apis_title')}</h2>
      <p style={{ color: 'var(--text-light)', fontSize: 13, marginBottom: 20 }}>{t('api_access_desc')}</p>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
        <div style={{ background: 'var(--bg-card)', border: '1px solid var(--border)', borderRadius: 8, padding: 16 }}>
          <h3 style={{ fontSize: 14, fontWeight: 600, marginBottom: 8 }}>{t('graphql_api')}</h3>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 8 }}>{t('graphql_desc')}</div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div>
              <span style={{ fontSize: 11, color: 'var(--text-light)' }}>{t('entity_endpoint')}</span>
              <code style={{ display: 'block', background: 'var(--bg)', border: '1px solid var(--border)', borderRadius: 4, padding: '6px 10px', fontSize: 12, marginTop: 2 }}>POST /graphql</code>
            </div>
            <div>
              <span style={{ fontSize: 11, color: 'var(--text-light)' }}>{t('metadata_endpoint')}</span>
              <code style={{ display: 'block', background: 'var(--bg)', border: '1px solid var(--border)', borderRadius: 4, padding: '6px 10px', fontSize: 12, marginTop: 2 }}>POST /metadata</code>
            </div>
            <div>
              <span style={{ fontSize: 11, color: 'var(--text-light)' }}>{t('sse_events')}</span>
              <code style={{ display: 'block', background: 'var(--bg)', border: '1px solid var(--border)', borderRadius: 4, padding: '6px 10px', fontSize: 12, marginTop: 2 }}>GET /events</code>
            </div>
          </div>
        </div>
        <div style={{ background: 'var(--bg-card)', border: '1px solid var(--border)', borderRadius: 8, padding: 16 }}>
          <h3 style={{ fontSize: 14, fontWeight: 600, marginBottom: 8 }}>{t('authentication')}</h3>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 8 }}>{t('auth_desc')}</div>
          <div style={{ fontSize: 12, color: 'var(--text-light)' }}>
            <strong>Step 1:</strong> <code>getLoginTokenFromCredentials(email, password)</code><br />
            <strong>Step 2:</strong> <code>getAccessTokensFromLoginToken(loginToken)</code><br />
            <strong>Step 3:</strong> Use <code>Authorization: Bearer &lt;accessToken&gt;</code>
          </div>
        </div>
      </div>
    </div>
  )
}

export default function App() {
  return (
    <>
    <CommandPalette />
    <Routes>
      <Route path="/login" element={<GuestRoute><LoginPage /></GuestRoute>} />
      <Route path="/signup" element={<GuestRoute><SignupPage /></GuestRoute>} />
      <Route path="/" element={<Navigate to="/crm" replace />} />
      <Route
        path="/crm"
        element={
          <ProtectedRoute>
            <Layout><CrmDashboard /></Layout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/objects/:plural"
        element={
          <ProtectedRoute>
            <Layout><RecordListPage /></Layout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/object/:singular/:id"
        element={
          <ProtectedRoute>
            <Layout><RecordDetailPage /></Layout>
          </ProtectedRoute>
        }
      />

      {/* Settings routes wrapped with SettingsLayout */}
      <Route
        path="/settings"
        element={
          <ProtectedRoute>
            <Layout><SettingsLayout /></Layout>
          </ProtectedRoute>
        }
      >
        <Route index element={<Navigate to="/settings/data-model" replace />} />
        <Route path="profile" element={<SettingsProfilePage />} />
        <Route path="general" element={<SettingsGeneralPage />} />
        <Route path="data-model" element={<DataModelPage />} />
        <Route path="data-model/:objectName" element={<DataModelDetailPage />} />
        <Route path="members" element={<SettingsMembersPage />} />
        <Route path="apis" element={<SettingsApisPage />} />
      </Route>

      <Route
        path="/workflows"
        element={
          <ProtectedRoute>
            <Layout><WorkflowListPage /></Layout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/workflows/:workflowId"
        element={
          <ProtectedRoute>
            <Layout><WorkflowEditorPage /></Layout>
          </ProtectedRoute>
        }
      />
    </Routes>
    </>
  )
}
