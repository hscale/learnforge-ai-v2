import { useState, useEffect } from 'react'
import { useLocale } from '../../hooks/useLocale'
import { getValidToken } from '../../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

interface Stats {
  totalWorkspaces: number
  totalUsers: number
  activeUsers24h: number
  totalRecords: number
  storageUsedBytes: number
  recentSignups7d: number
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
  return (bytes / (1024 * 1024 * 1024)).toFixed(2) + ' GB'
}

export default function PlatformDashboardPage() {
  const { t } = useLocale()
  const [stats, setStats] = useState<Stats | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    async function load() {
      try {
        const token = await getValidToken()
        const res = await fetch(`${API_URL}/platform/api/stats`, {
          headers: { Authorization: `Bearer ${token}` },
        })
        if (!res.ok) throw new Error('Failed to fetch stats')
        setStats(await res.json())
      } catch (e: any) {
        setError(e.message)
      }
    }
    load()
  }, [])

  if (error) return <div className="platform-empty">{t('error_loading')}: {error}</div>
  if (!stats) return <div className="platform-loading">{t('loading')}</div>

  const cards = [
    { label: t('total_workspaces'), value: stats.totalWorkspaces },
    { label: t('total_users'), value: stats.totalUsers },
    { label: t('active_users_24h'), value: stats.activeUsers24h },
    { label: t('total_records'), value: stats.totalRecords.toLocaleString() },
    { label: t('storage_used'), value: formatBytes(stats.storageUsedBytes) },
    { label: t('recent_signups'), value: stats.recentSignups7d },
  ]

  return (
    <div>
      <h1 className="platform-page-title">{t('platform_dashboard')}</h1>
      <div className="platform-kpi-grid">
        {cards.map(card => (
          <div key={card.label} className="platform-kpi-card">
            <div className="kpi-label">{card.label}</div>
            <div className="kpi-value">{card.value}</div>
          </div>
        ))}
      </div>
    </div>
  )
}
