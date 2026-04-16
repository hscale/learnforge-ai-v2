import { lazy, Suspense } from 'react'
import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuth } from './hooks/useAuth'
import { useLocale } from './hooks/useLocale'
import LoginPage from './pages/LoginPage'
import SignupPage from './pages/SignupPage'
import AIHomePage from './pages/AIHomePage'
import CrmDashboard from './pages/CrmDashboard'
import RecordListPage from './pages/RecordListPage'
import RecordDetailPage from './pages/RecordDetailPage'
import DataModelPage from './pages/DataModelPage'
import DataModelDetailPage from './pages/DataModelDetailPage'
import WorkflowListPage from './pages/WorkflowListPage'
import WorkflowEditorPage from './pages/WorkflowEditorPage'
import WorkflowExecutionsPage from './pages/WorkflowExecutionsPage'
import InboxPage from './pages/InboxPage'
import DashboardPage from './pages/DashboardPage'
import CommandPalette from './components/CommandPalette'
import Layout from './components/Layout'
import SettingsLayout from './components/SettingsLayout'
import SettingsModulesPage from './pages/SettingsModulesPage'
import SettingsMembersPageNew from './pages/SettingsMembersPage'
import SettingsRolesPage from './pages/SettingsRolesPage'
import AuditLogPage from './pages/AuditLogPage'
import SettingsWorkspacePage from './pages/SettingsWorkspacePage'
import SettingsAccountPage from './pages/SettingsAccountPage'
import SettingsAppearancePage from './pages/SettingsAppearancePage'
import SettingsWorkspacesPage from './pages/SettingsWorkspacesPage'
import LanguageSettingsPage from './pages/LanguageSettingsPage'
import TranslationManager from './components/TranslationManager'
import OnboardingPage from './pages/OnboardingPage'
import SettingsNavigationPage from './pages/SettingsNavigationPage'
import SettingsChannelsPage from './pages/SettingsChannelsPage'
import SettingsEmailAccountsPage from './pages/SettingsEmailAccountsPage'
import LearnForgePage from './pages/LearnForgePage'
import LFProgressPage from './pages/LFProgressPage'
import LFCoursePage from './pages/LFCoursePage'
import W5HDashboardPage from './pages/W5HDashboardPage'

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuth()
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

function GuestRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuth()
  if (isAuthenticated) return <Navigate to="/learnforge" replace />
  return <>{children}</>
}

function PlatformRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, isPlatformAdmin } = useAuth()
  if (!isAuthenticated) return <Navigate to="/login" replace />
  if (!isPlatformAdmin) return <Navigate to="/ai" replace />
  return <>{children}</>
}

// Lazy-loaded Mail module — heavy composer + sanitizer shouldn't inflate the main bundle
const MailPage = lazy(() => import('./pages/MailPage'))

const mailRouteElement = (
  <ProtectedRoute>
    <Layout>
      <Suspense fallback={<div style={{ padding: 40, color: 'var(--text-light)' }}>Loading...</div>}>
        <MailPage />
      </Suspense>
    </Layout>
  </ProtectedRoute>
)

// Lazy-loaded platform admin pages
const PlatformLayout = lazy(() => import('./components/PlatformLayout'))
const PlatformDashboardPage = lazy(() => import('./pages/platform/PlatformDashboardPage'))
const PlatformWorkspacesPage = lazy(() => import('./pages/platform/PlatformWorkspacesPage'))
const PlatformUsersPage = lazy(() => import('./pages/platform/PlatformUsersPage'))
const PlatformSettingsPage = lazy(() => import('./pages/platform/PlatformSettingsPage'))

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
      <Route path="/auth" element={<GuestRoute><LoginPage /></GuestRoute>} />
      <Route path="/" element={<Navigate to="/learnforge" replace />} />
      <Route
        path="/onboarding"
        element={
          <ProtectedRoute>
            <OnboardingPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/ai"
        element={
          <ProtectedRoute>
            <Layout><AIHomePage /></Layout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/dashboard"
        element={
          <ProtectedRoute>
            <Layout><DashboardPage /></Layout>
          </ProtectedRoute>
        }
      />

      {/* LearnForge AI — Course Generation */}
      <Route path="/learnforge" element={<ProtectedRoute><Layout><LearnForgePage /></Layout></ProtectedRoute>} />
      <Route path="/learnforge/progress/:id" element={<ProtectedRoute><Layout><LFProgressPage /></Layout></ProtectedRoute>} />
      <Route path="/learnforge/course/:id" element={<ProtectedRoute><Layout><LFCoursePage /></Layout></ProtectedRoute>} />
      <Route path="/learnforge/dashboard" element={<ProtectedRoute><Layout><W5HDashboardPage /></Layout></ProtectedRoute>} />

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
        <Route index element={<Navigate to="/settings/general" replace />} />
        <Route path="profile" element={<SettingsAccountPage />} />
        <Route path="general" element={<SettingsWorkspacePage />} />
        <Route path="appearance" element={<SettingsAppearancePage />} />
        <Route path="workspaces" element={<SettingsWorkspacesPage />} />
        <Route path="data-model" element={<DataModelPage />} />
        <Route path="data-model/:objectName" element={<DataModelDetailPage />} />
        <Route path="members" element={<SettingsMembersPageNew />} />
        <Route path="roles" element={<SettingsRolesPage />} />
        <Route path="modules" element={<SettingsModulesPage />} />
        <Route path="languages" element={<LanguageSettingsPage />} />
        <Route path="translations" element={<TranslationManager />} />
        <Route path="navigation" element={<SettingsNavigationPage />} />
        <Route path="channels" element={<SettingsChannelsPage />} />
        <Route path="email-accounts" element={<SettingsEmailAccountsPage />} />
        <Route path="apis" element={<SettingsApisPage />} />
        <Route path="audit-log" element={<AuditLogPage />} />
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
      <Route
        path="/workflows/:workflowId/executions"
        element={
          <ProtectedRoute>
            <Layout><WorkflowExecutionsPage /></Layout>
          </ProtectedRoute>
        }
      />
      <Route
        path="/tasks"
        element={
          <ProtectedRoute>
            <Layout><InboxPage /></Layout>
          </ProtectedRoute>
        }
      />
      <Route path="/inbox" element={<Navigate to="/tasks" replace />} />

      <Route path="/mail" element={mailRouteElement} />
      <Route path="/mail/:folder" element={mailRouteElement} />
      <Route path="/mail/:folder/:threadId" element={mailRouteElement} />

      {/* Platform admin routes (lazy-loaded) */}
      <Route
        path="/platform"
        element={
          <PlatformRoute>
            <Suspense fallback={<div style={{ padding: 40, color: 'var(--text-light)' }}>Loading...</div>}>
              <PlatformLayout />
            </Suspense>
          </PlatformRoute>
        }
      >
        <Route index element={<Suspense fallback={null}><PlatformDashboardPage /></Suspense>} />
        <Route path="workspaces" element={<Suspense fallback={null}><PlatformWorkspacesPage /></Suspense>} />
        <Route path="users" element={<Suspense fallback={null}><PlatformUsersPage /></Suspense>} />
        <Route path="settings" element={<Suspense fallback={null}><PlatformSettingsPage /></Suspense>} />
      </Route>
    </Routes>
    </>
  )
}
