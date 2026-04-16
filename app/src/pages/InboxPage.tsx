import { useState, useCallback } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useQuery, useMutation } from '@apollo/client/react'
import { IconInbox, IconCheck, IconX } from '@tabler/icons-react'
import { client, getValidToken } from '../graphql/client'
import { useLocale } from '../hooks/useLocale'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9093'

const MY_TASKS = gql`
  query {
    myTasks {
      totalCount
      edges {
        node {
          id
          sourceType
          sourceId
          title
          description
          recordId
          objectName
          moduleName
          priority
          status
          dueAt
          createdAt
        }
      }
    }
  }
`

const COMPLETE_TASK = gql`
  mutation($input: CompleteHumanTaskInput!) {
    completeHumanTask(input: $input)
  }
`

type TaskNode = {
  id: string
  sourceType: string
  sourceId: string
  title: string
  description: string
  recordId: string | null
  objectName: string | null
  moduleName: string | null
  priority: string
  status: string
  dueAt: string | null
  createdAt: string
}

function relativeTime(dateStr: string): string {
  const now = Date.now()
  const then = new Date(dateStr).getTime()
  const diffMs = now - then
  const diffMin = Math.floor(diffMs / 60000)
  if (diffMin < 1) return 'just now'
  if (diffMin < 60) return `${diffMin}m ago`
  const diffHr = Math.floor(diffMin / 60)
  if (diffHr < 24) return `${diffHr}h ago`
  const diffDay = Math.floor(diffHr / 24)
  return `${diffDay}d ago`
}

function typeBadgeStyle(sourceType: string): { background: string; color: string } {
  switch (sourceType) {
    case 'approval': return { background: 'var(--warning-bg)', color: 'var(--warning-text)' }
    case 'sla_breach': return { background: 'var(--error-bg)', color: 'var(--error-text)' }
    default: return { background: 'var(--info-bg)', color: 'var(--info-text)' }
  }
}

function priorityBadgeStyle(priority: string): { background: string; color: string } {
  switch (priority) {
    case 'urgent': return { background: 'var(--error-bg)', color: 'var(--error-text)' }
    case 'high': return { background: 'var(--warning-bg)', color: 'var(--warning-text)' }
    case 'normal': return { background: 'var(--info-bg)', color: 'var(--info-text)' }
    default: return { background: 'var(--neutral-bg)', color: 'var(--neutral-text)' }
  }
}

export default function InboxPage() {
  const { t } = useLocale()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()

  // Pre-filter from URL params: ?type=workflow_approval or ?filter=overdue
  const urlType = searchParams.get('type')
  const urlFilter = searchParams.get('filter')
  const initialType = urlType === 'workflow_approval' ? 'approval' : 'all'
  const initialSort = urlFilter === 'overdue' ? 'dueAt' : 'createdAt'

  const [filterType, setFilterType] = useState(initialType)
  const [filterModule, setFilterModule] = useState('all')
  const [filterPriority, setFilterPriority] = useState('all')
  const [sortBy, setSortBy] = useState(initialSort)
  const [filterOverdue] = useState(urlFilter === 'overdue')

  const [dialogTask, setDialogTask] = useState<TaskNode | null>(null)
  const [dialogAction, setDialogAction] = useState<'approve' | 'reject'>('approve')
  const [dialogComment, setDialogComment] = useState('')
  const [dialogError, setDialogError] = useState('')

  const { data, loading, refetch } = useQuery(MY_TASKS, { client, fetchPolicy: 'network-only' })
  const [completeTask, { loading: completing }] = useMutation(COMPLETE_TASK, { client })

  const tasks: TaskNode[] = (data?.myTasks?.edges || []).map((e: { node: TaskNode }) => e.node)

  const now = new Date().toISOString()
  const filtered = tasks
    .filter(t => filterType === 'all' || t.sourceType === filterType)
    .filter(t => filterModule === 'all' || t.moduleName === filterModule)
    .filter(t => filterPriority === 'all' || t.priority === filterPriority)
    .filter(t => !filterOverdue || (t.dueAt && t.dueAt < now))

  const sorted = [...filtered].sort((a, b) => {
    if (sortBy === 'dueAt') {
      return (a.dueAt || '').localeCompare(b.dueAt || '')
    }
    if (sortBy === 'priority') {
      const order: Record<string, number> = { urgent: 0, high: 1, normal: 2, low: 3 }
      return (order[a.priority] ?? 9) - (order[b.priority] ?? 9)
    }
    return (b.createdAt || '').localeCompare(a.createdAt || '')
  })

  const modules = Array.from(new Set(tasks.map(t => t.moduleName).filter(Boolean))) as string[]

  const handleRowClick = (task: TaskNode) => {
    // LearnForge tasks navigate to the progress page
    if (task.moduleName === 'learnforge' && task.recordId) {
      navigate(`/learnforge/progress/${task.recordId}`)
      return
    }
    if (task.recordId && task.objectName) {
      navigate(`/object/${task.objectName}/${task.recordId}`)
    }
  }

  const openDialog = (task: TaskNode, action: 'approve' | 'reject') => {
    setDialogTask(task)
    setDialogAction(action)
    setDialogComment('')
    setDialogError('')
  }

  const handleSubmitAction = useCallback(async () => {
    if (!dialogTask) return
    if (dialogAction === 'reject' && !dialogComment.trim()) {
      setDialogError(t('comment_required'))
      return
    }
    try {
      // LearnForge reviews use the REST endpoint instead of GraphQL
      if (dialogTask.moduleName === 'learnforge' && dialogTask.recordId) {
        const token = await getValidToken()
        const res = await fetch(`${API_URL}/learnforge/jobs/${dialogTask.recordId}/review`, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            ...(token ? { Authorization: `Bearer ${token}` } : {}),
          },
          body: JSON.stringify({
            action: dialogAction,
            note: dialogComment.trim(),
          }),
        })
        if (!res.ok) {
          const body = await res.json().catch(() => ({}))
          throw new Error(body.error || `Error ${res.status}`)
        }
      } else {
        await completeTask({
          variables: {
            input: {
              taskId: dialogTask.sourceId,
              action: dialogAction,
              comment: dialogComment.trim(),
            },
          },
        })
      }
      setDialogTask(null)
      refetch()
    } catch (err: unknown) {
      setDialogError(err instanceof Error ? err.message : 'Error')
    }
  }, [dialogTask, dialogAction, dialogComment, completeTask, refetch, t])

  if (loading) {
    return (
      <div className="inbox-page">
        <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>{t('my_tasks')}</h2>
        <div className="inbox-empty">{t('loading')}</div>
      </div>
    )
  }

  return (
    <div className="inbox-page">
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>{t('my_tasks')}</h2>

      {/* Filters */}
      <div className="inbox-filters">
        <select value={filterType} onChange={e => setFilterType(e.target.value)}>
          <option value="all">{t('type')}: {t('filter')} — All</option>
          <option value="approval">{t('workflow_approval')}</option>
          <option value="task">{t('workflow_task')}</option>
          <option value="sla_breach">{t('sla_breach')}</option>
        </select>
        <select value={filterModule} onChange={e => setFilterModule(e.target.value)}>
          <option value="all">{t('module_label')}: All</option>
          {modules.map(m => <option key={m} value={m}>{m}</option>)}
        </select>
        <select value={filterPriority} onChange={e => setFilterPriority(e.target.value)}>
          <option value="all">{t('priority')}: All</option>
          <option value="urgent">Urgent</option>
          <option value="high">High</option>
          <option value="normal">Normal</option>
          <option value="low">Low</option>
        </select>
        <select value={sortBy} onChange={e => setSortBy(e.target.value)}>
          <option value="createdAt">{t('sort')}: {t('created_label')}</option>
          <option value="dueAt">{t('sort')}: {t('due_date')}</option>
          <option value="priority">{t('sort')}: {t('priority')}</option>
        </select>
      </div>

      {sorted.length === 0 ? (
        <div className="inbox-empty">
          <IconInbox size={48} stroke={1} style={{ marginBottom: 12, opacity: 0.4 }} />
          <div>{t('no_pending_tasks')}</div>
        </div>
      ) : (
        <table className="inbox-table">
          <thead>
            <tr>
              <th>{t('title')}</th>
              <th>{t('type')}</th>
              <th>{t('module_label')}</th>
              <th>{t('priority')}</th>
              <th>{t('due_date')}</th>
              <th>{t('time_just_now').includes('ago') ? 'Age' : 'Age'}</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {sorted.map(task => (
              <tr key={task.id} onClick={() => handleRowClick(task)}>
                <td style={{ fontWeight: 500, color: 'var(--text)' }}>{task.title}</td>
                <td>
                  <span className="inbox-badge" style={typeBadgeStyle(task.sourceType)}>
                    {task.sourceType === 'approval' ? t('workflow_approval')
                      : task.sourceType === 'sla_breach' ? t('sla_breach')
                      : t('workflow_task')}
                  </span>
                </td>
                <td style={{ color: 'var(--text-light)' }}>{task.moduleName || '—'}</td>
                <td>
                  <span className="inbox-badge" style={priorityBadgeStyle(task.priority)}>
                    {task.priority}
                  </span>
                </td>
                <td style={{ color: 'var(--text-light)', fontSize: 12 }}>
                  {task.dueAt ? new Date(task.dueAt).toLocaleDateString() : '—'}
                </td>
                <td style={{ color: 'var(--text-light)', fontSize: 12 }}>
                  {relativeTime(task.createdAt)}
                </td>
                <td onClick={e => e.stopPropagation()}>
                  {task.sourceType === 'approval' && (
                    <div style={{ display: 'flex', gap: 4 }}>
                      <button
                        className="btn btn-sm"
                        style={{ background: 'var(--success-bg)', color: 'var(--success-text)', border: 'none', padding: '3px 8px', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                        onClick={() => openDialog(task, 'approve')}
                      >
                        <IconCheck size={12} /> {t('approve')}
                      </button>
                      <button
                        className="btn btn-sm"
                        style={{ background: 'var(--error-bg)', color: 'var(--error-text)', border: 'none', padding: '3px 8px', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                        onClick={() => openDialog(task, 'reject')}
                      >
                        <IconX size={12} /> {t('reject')}
                      </button>
                    </div>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {/* Approve/Reject Dialog */}
      {dialogTask && (
        <div className="approval-dialog-overlay" onClick={() => setDialogTask(null)}>
          <div className="approval-dialog" onClick={e => e.stopPropagation()}>
            <h3 style={{ fontSize: 16, fontWeight: 600, marginBottom: 8 }}>
              {dialogAction === 'approve' ? t('approve') : t('reject')}
            </h3>
            <p style={{ fontSize: 13, color: 'var(--text-light)', marginBottom: 4 }}>
              {dialogTask.title}
            </p>
            <textarea
              className="approval-dialog-textarea"
              placeholder={t('add_comment')}
              value={dialogComment}
              onChange={e => setDialogComment(e.target.value)}
            />
            {dialogError && (
              <div style={{ fontSize: 12, color: 'var(--error-text)', marginBottom: 8 }}>{dialogError}</div>
            )}
            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
              <button
                className="btn btn-ghost"
                style={{ padding: '6px 14px', fontSize: 13, cursor: 'pointer' }}
                onClick={() => setDialogTask(null)}
              >
                {t('cancel')}
              </button>
              <button
                className="btn"
                style={{
                  padding: '6px 14px',
                  fontSize: 13,
                  cursor: 'pointer',
                  background: dialogAction === 'approve' ? 'var(--success-text)' : 'var(--danger)',
                  color: 'var(--text-on-primary)',
                  border: 'none',
                  borderRadius: 6,
                }}
                disabled={completing}
                onClick={handleSubmitAction}
              >
                {completing ? t('loading') : dialogAction === 'approve' ? t('approve') : t('reject')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
