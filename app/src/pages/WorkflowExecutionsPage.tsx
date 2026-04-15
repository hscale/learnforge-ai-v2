import { useState, useCallback } from 'react'
import { useParams } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useQuery, useMutation } from '@apollo/client/react'
import { useLocale } from '../hooks/useLocale'
import { client } from '../graphql/client'
import ExecutionTimeline from '../components/ExecutionTimeline'
import { IconRefresh, IconPlayerStop, IconChevronDown, IconChevronRight } from '@tabler/icons-react'

const LIST_EXECUTIONS = gql`
  query($definitionId: String!) {
    workflowExecutions(definitionId: $definitionId) {
      totalCount
      edges {
        node {
          id status triggerRecordId triggerObjectName currentNodeId startedAt completedAt errorMessage
        }
      }
    }
  }
`

const GET_EXECUTION = gql`
  query($id: String!) {
    workflowExecution(id: $id) {
      id status triggerRecordId triggerObjectName context startedAt completedAt errorMessage
      nodeStates { nodeId nodeType status input output errorMessage startedAt completedAt }
    }
  }
`

const RETRY_EXECUTION = gql`
  mutation($id: String!) {
    retryWorkflowExecution(id: $id) { id status }
  }
`

const CANCEL_EXECUTION = gql`
  mutation($id: String!) {
    cancelWorkflowExecution(id: $id) { id status }
  }
`

interface ExecutionNode {
  id: string
  status: string
  triggerRecordId?: string
  triggerObjectName?: string
  currentNodeId?: string
  startedAt: string
  completedAt?: string
  errorMessage?: string
}

const STATUS_BADGE: Record<string, { bg: string; text: string }> = {
  running: { bg: 'var(--info-bg, #dbeafe)', text: 'var(--info-text, #2563eb)' },
  paused: { bg: 'var(--warning-bg, #fef3c7)', text: 'var(--warning-text, #d97706)' },
  completed: { bg: 'var(--success-bg, #dcfce7)', text: 'var(--success-text, #16a34a)' },
  failed: { bg: 'var(--error-bg, #fef2f2)', text: 'var(--error-text, #dc2626)' },
  cancelled: { bg: 'var(--neutral-bg, #f1f5f9)', text: 'var(--neutral-text, #64748b)' },
}

export default function WorkflowExecutionsPage({ workflowId: propWorkflowId }: { workflowId?: string }) {
  const params = useParams<{ workflowId: string }>()
  const definitionId = propWorkflowId || params.workflowId || ''
  const { t } = useLocale()
  const [expandedId, setExpandedId] = useState<string | null>(null)

  const { data, loading, refetch } = useQuery(LIST_EXECUTIONS, {
    variables: { definitionId },
    client,
    skip: !definitionId,
    fetchPolicy: 'network-only',
  })

  const [retryExecution] = useMutation(RETRY_EXECUTION, { client })
  const [cancelExecution] = useMutation(CANCEL_EXECUTION, { client })

  const executions: ExecutionNode[] = ((data as any)?.workflowExecutions?.edges || []).map((e: any) => e.node)

  const handleRetry = useCallback(async (id: string, e: React.MouseEvent) => {
    e.stopPropagation()
    await retryExecution({ variables: { id } })
    refetch()
  }, [retryExecution, refetch])

  const handleCancel = useCallback(async (id: string, e: React.MouseEvent) => {
    e.stopPropagation()
    await cancelExecution({ variables: { id } })
    refetch()
  }, [cancelExecution, refetch])

  if (loading) {
    return <div style={{ padding: 24, color: 'var(--text-light)' }}>{t('loading')}</div>
  }

  if (!definitionId) {
    return <div style={{ padding: 24, color: 'var(--text-light)' }}>{t('no_records')}</div>
  }

  return (
    <div style={{ padding: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2 style={{ fontSize: 18, fontWeight: 600, color: 'var(--text-heading)', margin: 0 }}>
          {t('executions')} ({(data as any)?.workflowExecutions?.totalCount || 0})
        </h2>
        <button className="btn btn-ghost btn-sm" onClick={() => refetch()} style={{ display: 'flex', alignItems: 'center', gap: 4, fontSize: 12 }}>
          <IconRefresh size={14} stroke={1.5} />
          {t('loading').replace('...', '')}
        </button>
      </div>

      {executions.length === 0 ? (
        <div style={{ padding: 32, textAlign: 'center', color: 'var(--text-light)', fontSize: 13 }}>
          {t('no_records')}
        </div>
      ) : (
        <table className="record-table" style={{ width: '100%' }}>
          <thead>
            <tr>
              <th style={{ width: 30 }}></th>
              <th>{t('status')}</th>
              <th>{t('trigger_record')}</th>
              <th>{t('started_at')}</th>
              <th>{t('duration_label')}</th>
              <th style={{ width: 120 }}></th>
            </tr>
          </thead>
          <tbody>
            {executions.map((exec) => {
              const isExpanded = expandedId === exec.id
              const badge = STATUS_BADGE[exec.status] || STATUS_BADGE.cancelled
              return (
                <ExecutionRow
                  key={exec.id}
                  exec={exec}
                  badge={badge}
                  isExpanded={isExpanded}
                  onToggle={() => setExpandedId(isExpanded ? null : exec.id)}
                  onRetry={handleRetry}
                  onCancel={handleCancel}
                  t={t}
                />
              )
            })}
          </tbody>
        </table>
      )}
    </div>
  )
}

function ExecutionRow({
  exec,
  badge,
  isExpanded,
  onToggle,
  onRetry,
  onCancel,
  t,
}: {
  exec: ExecutionNode
  badge: { bg: string; text: string }
  isExpanded: boolean
  onToggle: () => void
  onRetry: (id: string, e: React.MouseEvent) => void
  onCancel: (id: string, e: React.MouseEvent) => void
  t: (key: string) => string
}) {
  return (
    <>
      <tr onClick={onToggle} style={{ cursor: 'pointer' }}>
        <td>
          {isExpanded ? <IconChevronDown size={14} stroke={1.5} /> : <IconChevronRight size={14} stroke={1.5} />}
        </td>
        <td>
          <span style={{
            display: 'inline-block', padding: '2px 8px', borderRadius: 10, fontSize: 11, fontWeight: 600,
            background: badge.bg, color: badge.text, textTransform: 'uppercase',
          }}>
            {exec.status}
          </span>
        </td>
        <td style={{ fontSize: 13, color: 'var(--text-light)' }}>
          {exec.triggerObjectName || '—'}
          {exec.triggerRecordId && (
            <span style={{ marginLeft: 4, fontSize: 11, color: 'var(--text-light)' }}>
              ({exec.triggerRecordId.slice(0, 8)})
            </span>
          )}
        </td>
        <td style={{ fontSize: 12, color: 'var(--text-light)' }}>
          {exec.startedAt ? new Date(exec.startedAt).toLocaleString() : '—'}
        </td>
        <td style={{ fontSize: 12, color: 'var(--text-light)' }}>
          {exec.startedAt && exec.completedAt
            ? formatDurationMs(new Date(exec.completedAt).getTime() - new Date(exec.startedAt).getTime())
            : exec.status === 'running' ? '...' : '—'}
        </td>
        <td style={{ textAlign: 'right' }}>
          {exec.status === 'failed' && (
            <button
              className="btn btn-ghost btn-sm"
              style={{ fontSize: 11, padding: '2px 8px', display: 'inline-flex', alignItems: 'center', gap: 3 }}
              onClick={(e) => onRetry(exec.id, e)}
            >
              <IconRefresh size={12} stroke={1.5} />
              {t('retry_execution')}
            </button>
          )}
          {(exec.status === 'running' || exec.status === 'paused') && (
            <button
              className="btn btn-ghost btn-sm"
              style={{ fontSize: 11, padding: '2px 8px', color: 'var(--danger)', display: 'inline-flex', alignItems: 'center', gap: 3 }}
              onClick={(e) => onCancel(exec.id, e)}
            >
              <IconPlayerStop size={12} stroke={1.5} />
              {t('cancel_execution')}
            </button>
          )}
        </td>
      </tr>
      {isExpanded && (
        <tr>
          <td colSpan={6} style={{ padding: 0 }}>
            <ExecutionDetail executionId={exec.id} t={t} />
          </td>
        </tr>
      )}
    </>
  )
}

function ExecutionDetail({ executionId, t }: { executionId: string; t: (key: string) => string }) {
  const { data, loading } = useQuery(GET_EXECUTION, {
    variables: { id: executionId },
    client,
    fetchPolicy: 'network-only',
  })

  if (loading) {
    return <div style={{ padding: 16, color: 'var(--text-light)', fontSize: 13 }}>{t('loading')}</div>
  }

  const exec = (data as any)?.workflowExecution
  if (!exec) return null

  return (
    <div className="execution-detail">
      <div className="execution-header">
        <span style={{ fontSize: 13, fontWeight: 500, color: 'var(--text)' }}>{t('node_timeline')}</span>
        {exec.errorMessage && (
          <span style={{ fontSize: 12, color: 'var(--error-text)', marginLeft: 12 }}>{exec.errorMessage}</span>
        )}
      </div>
      <ExecutionTimeline nodeStates={exec.nodeStates || []} />
    </div>
  )
}

function formatDurationMs(ms: number): string {
  if (ms < 1000) return `${ms}ms`
  const secs = Math.floor(ms / 1000)
  if (secs < 60) return `${secs}s`
  const mins = Math.floor(secs / 60)
  if (mins < 60) return `${mins}m ${secs % 60}s`
  const hrs = Math.floor(mins / 60)
  return `${hrs}h ${mins % 60}m`
}
