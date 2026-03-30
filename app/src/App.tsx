import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuth } from './hooks/useAuth'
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
  return (
    <div style={{ maxWidth: 500 }}>
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>Profile</h2>
      <p style={{ color: 'var(--text-light)', fontSize: 13 }}>Manage your personal profile settings.</p>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16, marginTop: 20 }}>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>Display Name</div>
          <input type="text" style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }} placeholder="Your name" />
        </div>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>Email</div>
          <input type="email" style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }} placeholder="your@email.com" />
        </div>
      </div>
    </div>
  )
}

function SettingsGeneralPage() {
  return (
    <div style={{ maxWidth: 500 }}>
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>General</h2>
      <p style={{ color: 'var(--text-light)', fontSize: 13 }}>Workspace-level settings.</p>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16, marginTop: 20 }}>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>Workspace Name</div>
          <input type="text" style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none' }} placeholder="My Workspace" />
        </div>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 4 }}>Timezone</div>
          <select style={{ width: '100%', padding: '8px 12px', border: '1px solid var(--border)', borderRadius: 6, fontSize: 14, outline: 'none', background: 'var(--bg-card)' }}>
            <option>UTC</option>
            <option>America/New_York</option>
            <option>America/Los_Angeles</option>
            <option>Europe/London</option>
            <option>Asia/Tokyo</option>
          </select>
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
        <Route path="members" element={<div style={{ color: 'var(--text-light)', fontSize: 13 }}>Members settings coming soon.</div>} />
        <Route path="apis" element={<div style={{ color: 'var(--text-light)', fontSize: 13 }}>APIs & Webhooks settings coming soon.</div>} />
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
