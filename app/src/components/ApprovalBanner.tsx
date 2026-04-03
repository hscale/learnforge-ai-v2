import { useState, useCallback, useEffect } from 'react'
import { gql } from '@apollo/client'
import { IconCheck, IconX, IconInfoCircle } from '@tabler/icons-react'
import { client } from '../graphql/client'
import { useAuth } from '../hooks/useAuth'
import { useLocale } from '../hooks/useLocale'

const RECORD_APPROVALS = gql`
  query($recordId: UUID!) {
    recordApprovals(recordId: $recordId)
  }
`

const COMPLETE_TASK = gql`
  mutation($input: CompleteHumanTaskInput!) {
    completeHumanTask(input: $input)
  }
`

type Approval = {
  id: string
  sourceId: string
  title: string
  description: string
  assigneeId: string
  status: string
  action?: string
  comment?: string
  completedBy?: string
  completedAt?: string
  createdAt: string
}

interface ApprovalBannerProps {
  recordId: string
  objectName: string
}

export default function ApprovalBanner({ recordId }: ApprovalBannerProps) {
  const { t } = useLocale()
  const { user } = useAuth()
  const [approvals, setApprovals] = useState<Approval[]>([])
  const [loading, setLoading] = useState(true)

  const [dialogAction, setDialogAction] = useState<'approve' | 'reject' | 'request_info' | null>(null)
  const [dialogApproval, setDialogApproval] = useState<Approval | null>(null)
  const [dialogComment, setDialogComment] = useState('')
  const [dialogError, setDialogError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const fetchApprovals = useCallback(async () => {
    try {
      const { data } = await client.query({
        query: RECORD_APPROVALS,
        variables: { recordId },
        fetchPolicy: 'network-only',
      })
      const raw = data?.recordApprovals
      if (Array.isArray(raw)) {
        setApprovals(raw)
      } else if (raw && typeof raw === 'object') {
        // May be returned as JSON — parse if string
        setApprovals(typeof raw === 'string' ? JSON.parse(raw) : [raw])
      } else {
        setApprovals([])
      }
    } catch {
      setApprovals([])
    } finally {
      setLoading(false)
    }
  }, [recordId])

  useEffect(() => {
    fetchApprovals()
  }, [fetchApprovals])

  const pendingForMe = approvals.find(
    a => a.status === 'pending' && a.assigneeId === user?.id
  )

  const history = approvals.filter(a => a.status !== 'pending')

  const openDialog = (approval: Approval, action: 'approve' | 'reject' | 'request_info') => {
    setDialogApproval(approval)
    setDialogAction(action)
    setDialogComment('')
    setDialogError('')
  }

  const handleSubmit = useCallback(async () => {
    if (!dialogApproval || !dialogAction) return
    if (dialogAction === 'reject' && !dialogComment.trim()) {
      setDialogError(t('comment_required'))
      return
    }
    setSubmitting(true)
    try {
      await client.mutate({
        mutation: COMPLETE_TASK,
        variables: {
          input: {
            taskId: dialogApproval.sourceId,
            action: dialogAction,
            comment: dialogComment.trim(),
          },
        },
      })
      setDialogAction(null)
      setDialogApproval(null)
      fetchApprovals()
    } catch (err: unknown) {
      setDialogError(err instanceof Error ? err.message : 'Error')
    } finally {
      setSubmitting(false)
    }
  }, [dialogApproval, dialogAction, dialogComment, fetchApprovals, t])

  if (loading || (!pendingForMe && history.length === 0)) return null

  return (
    <>
      {/* Pending approval banner */}
      {pendingForMe && (
        <div className="approval-banner">
          <div className="approval-banner-title">{pendingForMe.title || t('approval_pending')}</div>
          {pendingForMe.description && (
            <div className="approval-banner-desc">{pendingForMe.description}</div>
          )}
          <div className="approval-banner-actions">
            <button
              style={{
                padding: '6px 14px',
                fontSize: 13,
                border: 'none',
                borderRadius: 6,
                cursor: 'pointer',
                background: 'var(--success-text)',
                color: 'var(--text-on-primary)',
              }}
              onClick={() => openDialog(pendingForMe, 'approve')}
            >
              <IconCheck size={14} style={{ verticalAlign: 'middle', marginRight: 4 }} />
              {t('approve')}
            </button>
            <button
              style={{
                padding: '6px 14px',
                fontSize: 13,
                border: 'none',
                borderRadius: 6,
                cursor: 'pointer',
                background: 'var(--danger)',
                color: 'var(--text-on-primary)',
              }}
              onClick={() => openDialog(pendingForMe, 'reject')}
            >
              <IconX size={14} style={{ verticalAlign: 'middle', marginRight: 4 }} />
              {t('reject')}
            </button>
            <button
              style={{
                padding: '6px 14px',
                fontSize: 13,
                border: 'none',
                borderRadius: 6,
                cursor: 'pointer',
                background: 'var(--info-text)',
                color: 'var(--text-on-primary)',
              }}
              onClick={() => openDialog(pendingForMe, 'request_info')}
            >
              <IconInfoCircle size={14} style={{ verticalAlign: 'middle', marginRight: 4 }} />
              {t('request_info')}
            </button>
          </div>
        </div>
      )}

      {/* Approval history */}
      {history.length > 0 && (
        <div className="approval-history" style={{ marginBottom: 16 }}>
          <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 8, color: 'var(--text)' }}>
            {t('approval_history')}
          </div>
          {history.map(item => (
            <div key={item.id} className="approval-history-item">
              <span
                className="inbox-badge"
                style={{
                  background: item.action === 'approve' ? 'var(--success-bg)' : item.action === 'reject' ? 'var(--error-bg)' : 'var(--info-bg)',
                  color: item.action === 'approve' ? 'var(--success-text)' : item.action === 'reject' ? 'var(--error-text)' : 'var(--info-text)',
                }}
              >
                {item.action === 'approve' ? t('approval_approved')
                  : item.action === 'reject' ? t('approval_rejected')
                  : t('request_info')}
              </span>
              <span>{item.completedBy || '—'}</span>
              {item.completedAt && (
                <span>{new Date(item.completedAt).toLocaleString()}</span>
              )}
              {item.comment && (
                <span style={{ fontStyle: 'italic' }}>"{item.comment}"</span>
              )}
            </div>
          ))}
        </div>
      )}

      {/* Dialog */}
      {dialogAction && dialogApproval && (
        <div className="approval-dialog-overlay" onClick={() => setDialogAction(null)}>
          <div className="approval-dialog" onClick={e => e.stopPropagation()}>
            <h3 style={{ fontSize: 16, fontWeight: 600, marginBottom: 8 }}>
              {dialogAction === 'approve' ? t('approve')
                : dialogAction === 'reject' ? t('reject')
                : t('request_info')}
            </h3>
            <p style={{ fontSize: 13, color: 'var(--text-light)' }}>
              {dialogApproval.title}
            </p>
            <textarea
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
                onClick={() => setDialogAction(null)}
              >
                {t('cancel')}
              </button>
              <button
                style={{
                  padding: '6px 14px',
                  fontSize: 13,
                  cursor: 'pointer',
                  background: dialogAction === 'approve' ? 'var(--success-text)'
                    : dialogAction === 'reject' ? 'var(--danger)'
                    : 'var(--info-text)',
                  color: 'var(--text-on-primary)',
                  border: 'none',
                  borderRadius: 6,
                }}
                disabled={submitting}
                onClick={handleSubmit}
              >
                {submitting ? t('loading')
                  : dialogAction === 'approve' ? t('approve')
                  : dialogAction === 'reject' ? t('reject')
                  : t('request_info')}
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  )
}
