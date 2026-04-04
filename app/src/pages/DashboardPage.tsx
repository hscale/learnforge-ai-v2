import { gql } from '@apollo/client'
import { useQuery } from '@apollo/client/react'
import { client } from '../graphql/client'
import { useLocale } from '../hooks/useLocale'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import MetricCard from '../components/MetricCard'
import { IconBolt, IconCheckbox, IconCircleCheck, IconAlertTriangle, IconPlayerPlay, IconExclamationMark } from '@tabler/icons-react'

const DASHBOARD_QUERY = gql`
  query {
    dashboardMetrics
  }
`

export default function DashboardPage() {
  const { t } = useLocale()
  const navigate = useNavigate()
  const { data, loading } = useQuery(DASHBOARD_QUERY, { client, fetchPolicy: 'network-only' })
  const m = data?.dashboardMetrics || {}
  const [checkedOnboarding, setCheckedOnboarding] = useState(false)

  // Check if workspace needs onboarding (no modules installed)
  useEffect(() => {
    if (checkedOnboarding) return
    // Skip if user dismissed onboarding before
    if (sessionStorage.getItem('bpms_onboarding_skipped')) { setCheckedOnboarding(true); return }
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) { setCheckedOnboarding(true); return }
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { setCheckedOnboarding(true); return }
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ onboardingStatus { needsOnboarding } }' }),
    })
      .then(r => r.json())
      .then(d => {
        if (d?.data?.onboardingStatus?.needsOnboarding) {
          navigate('/onboarding', { replace: true })
        }
        setCheckedOnboarding(true)
      })
      .catch(() => setCheckedOnboarding(true))
  }, [navigate, checkedOnboarding])

  if (loading) return <div className="page-loading">{t('loading')}</div>

  return (
    <div className="dashboard-page">
      <h2>{t('dashboard')}</h2>
      <div className="metric-grid">
        <MetricCard label={t('active_workflows')} value={m.activeWorkflows || 0} link="/workflows" icon={<IconBolt size={24} />} />
        <MetricCard label={t('pending_tasks_count')} value={m.pendingTasks || 0} link="/tasks" icon={<IconCheckbox size={24} />} />
        <MetricCard label={t('pending_approvals_count')} value={m.pendingApprovals || 0} link="/tasks?type=workflow_approval" icon={<IconCircleCheck size={24} />} />
        <MetricCard label={t('overdue_items')} value={m.overdueItems || 0} link="/tasks?filter=overdue" icon={<IconAlertTriangle size={24} />} danger={m.overdueItems > 0} />
        <MetricCard label={t('execution_running')} value={m.runningExecutions || 0} link="/workflows" icon={<IconPlayerPlay size={24} />} />
        <MetricCard label={t('execution_failed')} value={m.failedExecutions || 0} link="/workflows" icon={<IconExclamationMark size={24} />} danger={m.failedExecutions > 0} />
      </div>
    </div>
  )
}
