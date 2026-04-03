import { useNavigate } from 'react-router-dom'

interface Props {
  label: string
  value: number
  link?: string
  icon?: React.ReactNode
  danger?: boolean
}

export default function MetricCard({ label, value, link, icon, danger }: Props) {
  const navigate = useNavigate()
  return (
    <div
      className="metric-card"
      onClick={() => link && navigate(link)}
      style={{ cursor: link ? 'pointer' : 'default' }}
    >
      {icon && <div style={{ marginBottom: 8, color: danger ? 'var(--danger)' : 'var(--primary)' }}>{icon}</div>}
      <div className="metric-card-label">{label}</div>
      <div className="metric-card-value" style={{ color: danger ? 'var(--danger)' : undefined }}>{value}</div>
    </div>
  )
}
