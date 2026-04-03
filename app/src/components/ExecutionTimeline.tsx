import { useLocale } from '../hooks/useLocale'

interface NodeState {
  nodeId: string
  nodeType: string
  status: string
  startedAt?: string
  completedAt?: string
  errorMessage?: string
}

interface Props {
  nodeStates: NodeState[]
}

export default function ExecutionTimeline({ nodeStates }: Props) {
  const { t } = useLocale()

  if (!nodeStates || nodeStates.length === 0) {
    return <div style={{ padding: 16, color: 'var(--text-light)', fontSize: 13 }}>{t('no_records')}</div>
  }

  return (
    <div className="execution-timeline">
      {nodeStates.map((ns, idx) => (
        <div key={ns.nodeId + '-' + idx}>
          <div className={`timeline-node timeline-node--${ns.status}`}>
            <span className={`timeline-dot timeline-dot--${ns.status}`} />
            <span style={{ fontWeight: 500, minWidth: 80 }}>{ns.nodeType}</span>
            <span style={{ flex: 1, color: 'var(--text-light)' }}>{ns.nodeId}</span>
            <span style={{ fontSize: 11 }}>
              {ns.status === 'completed' && t('execution_completed')}
              {ns.status === 'running' && t('execution_running')}
              {ns.status === 'failed' && t('execution_failed')}
              {ns.status === 'pending' && t('pending')}
              {ns.status === 'waiting' && t('awaiting_approval')}
              {ns.status === 'skipped' && '—'}
            </span>
            {ns.completedAt && ns.startedAt && (
              <span style={{ fontSize: 11, color: 'var(--text-light)', marginLeft: 8 }}>
                {formatDuration(ns.startedAt, ns.completedAt)}
              </span>
            )}
          </div>
          {ns.status === 'failed' && ns.errorMessage && (
            <div className="timeline-error">{ns.errorMessage}</div>
          )}
        </div>
      ))}
    </div>
  )
}

function formatDuration(start: string, end: string): string {
  const ms = new Date(end).getTime() - new Date(start).getTime()
  if (ms < 1000) return `${ms}ms`
  const secs = Math.floor(ms / 1000)
  if (secs < 60) return `${secs}s`
  const mins = Math.floor(secs / 60)
  if (mins < 60) return `${mins}m ${secs % 60}s`
  const hrs = Math.floor(mins / 60)
  return `${hrs}h ${mins % 60}m`
}
