import { useState, useEffect } from 'react'
import { useLocale } from '../../hooks/useLocale'
import { getValidToken } from '../../graphql/client'
import {
  IconBuilding,
  IconUsers,
  IconActivity,
  IconDatabase,
  IconServer,
  IconUserPlus,
} from '@tabler/icons-react'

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

  const cards: { label: string; value: string | number; icon: typeof IconBuilding; color: string }[] = [
    { label: t('total_workspaces'), value: stats.totalWorkspaces, icon: IconBuilding, color: 'var(--primary)' },
    { label: t('total_users'), value: stats.totalUsers, icon: IconUsers, color: 'var(--accent)' },
    { label: t('active_users_24h'), value: stats.activeUsers24h, icon: IconActivity, color: 'var(--success-text)' },
    { label: t('total_records'), value: stats.totalRecords.toLocaleString(), icon: IconDatabase, color: 'var(--info-text)' },
    { label: t('storage_used'), value: formatBytes(stats.storageUsedBytes), icon: IconServer, color: 'var(--warning-text)' },
    { label: t('recent_signups'), value: stats.recentSignups7d, icon: IconUserPlus, color: 'var(--purple-text)' },
  ]

  return (
    <div>
      <h1 className="platform-page-title">{t('platform_dashboard')}</h1>
      <div className="platform-kpi-grid">
        {cards.map(card => {
          const Icon = card.icon
          return (
            <div key={card.label} className="platform-kpi-card">
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 12 }}>
                <span className="kpi-label">{card.label}</span>
                <div style={{ width: 32, height: 32, borderRadius: 8, background: 'var(--bg)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  <Icon size={18} stroke={1.5} style={{ color: card.color }} />
                </div>
              </div>
              <div className="kpi-value">{card.value}</div>
            </div>
          )
        })}
      </div>
    </div>
  )
}
