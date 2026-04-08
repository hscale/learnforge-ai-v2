import { useLocale } from '../hooks/useLocale'
import {
  IconCheckbox,
  IconCircleCheck,
  IconPlus,
  IconReportAnalytics,
  IconAlertTriangle,
  IconActivity,
} from '@tabler/icons-react'

interface QuickActionCard {
  id: string
  labelKey: string
  icon: React.ReactNode
  message: string
  metricKey: string
  variant: 'default' | 'danger'
}

const CARDS: QuickActionCard[] = [
  { id: 'tasks', labelKey: 'ai_quick_action_tasks', icon: <IconCheckbox size={24} stroke={1.5} />, message: 'Show my pending tasks', metricKey: 'pendingTasks', variant: 'default' },
  { id: 'approvals', labelKey: 'ai_quick_action_approvals', icon: <IconCircleCheck size={24} stroke={1.5} />, message: 'Show my pending approvals', metricKey: 'pendingApprovals', variant: 'default' },
  { id: 'create', labelKey: 'ai_quick_action_create', icon: <IconPlus size={24} stroke={1.5} />, message: 'Help me create a new record', metricKey: '', variant: 'default' },
  { id: 'summary', labelKey: 'ai_quick_action_summary', icon: <IconReportAnalytics size={24} stroke={1.5} />, message: 'Give me a summary of today', metricKey: '', variant: 'default' },
  { id: 'overdue', labelKey: 'ai_quick_action_overdue', icon: <IconAlertTriangle size={24} stroke={1.5} />, message: 'Show overdue items', metricKey: 'overdueItems', variant: 'danger' },
  { id: 'activity', labelKey: 'ai_quick_action_activity', icon: <IconActivity size={24} stroke={1.5} />, message: 'Show recent activity', metricKey: '', variant: 'default' },
]

interface Props {
  metrics: Record<string, number>
  onAction: (message: string) => void
}

export default function QuickActionCards({ metrics, onAction }: Props) {
  const { t } = useLocale()

  return (
    <div className="quick-action-grid">
      {CARDS.map(card => {
        const count = card.metricKey ? (metrics[card.metricKey] || 0) : -1
        const isDanger = card.variant === 'danger' && count > 0
        return (
          <button
            key={card.id}
            className={`quick-action-card${isDanger ? ' quick-action-card--danger' : ''}`}
            onClick={() => onAction(card.message)}
          >
            <div className="quick-action-icon">{card.icon}</div>
            <div className="quick-action-label">{t(card.labelKey)}</div>
            {count >= 0 && (
              <div className={`quick-action-count${isDanger ? ' quick-action-count--danger' : ''}`}>
                {count}
              </div>
            )}
          </button>
        )
      })}
    </div>
  )
}
