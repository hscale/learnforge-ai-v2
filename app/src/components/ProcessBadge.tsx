import { useState, useEffect } from 'react'
import { gql } from '@apollo/client'
import { client } from '../graphql/client'
import { useLocale } from '../hooks/useLocale'

interface ProcessBadgeProps {
  recordId: string
  objectName: string
}

const RECORD_APPROVALS_QUERY = gql`
  query RecordApprovals($recordId: UUID!) {
    recordApprovals(recordId: $recordId) {
      id
      status
      timeoutAt
      completedAt
    }
  }
`

type ApprovalStatus = 'pending' | 'approved' | 'rejected' | 'timeout' | 'completed'

interface Approval {
  id: string
  status: ApprovalStatus
  timeoutAt: string | null
  completedAt: string | null
}

type BadgeVariant = 'warning' | 'info' | 'success' | 'error' | 'overdue'

function determineBadge(approvals: Approval[]): { variant: BadgeVariant; labelKey: string } | null {
  if (!approvals || approvals.length === 0) return null

  const now = new Date()

  // Check for overdue (pending with expired timeout)
  const hasOverdue = approvals.some(
    (a) => a.status === 'pending' && a.timeoutAt && new Date(a.timeoutAt) < now
  )
  if (hasOverdue) return { variant: 'overdue', labelKey: 'overdue' }

  // Check for any rejected
  const hasRejected = approvals.some((a) => a.status === 'rejected')
  if (hasRejected) return { variant: 'error', labelKey: 'failed' }

  // Check for pending approvals
  const hasPending = approvals.some((a) => a.status === 'pending')
  if (hasPending) return { variant: 'warning', labelKey: 'awaiting_approval' }

  // All completed/approved
  const allDone = approvals.every(
    (a) => a.status === 'approved' || a.status === 'completed'
  )
  if (allDone) return { variant: 'success', labelKey: 'completed' }

  // Fallback: in progress
  return { variant: 'info', labelKey: 'in_progress' }
}

export default function ProcessBadge({ recordId, objectName }: ProcessBadgeProps) {
  const { t } = useLocale()
  const [badge, setBadge] = useState<{ variant: BadgeVariant; labelKey: string } | null>(null)

  useEffect(() => {
    if (!recordId || !objectName) return

    let cancelled = false

    client
      .query({
        query: RECORD_APPROVALS_QUERY,
        variables: { recordId },
        fetchPolicy: 'network-only',
      })
      .then(({ data }) => {
        if (cancelled) return
        const approvals: Approval[] = data?.recordApprovals || []
        setBadge(determineBadge(approvals))
      })
      .catch(() => {
        if (!cancelled) setBadge(null)
      })

    return () => {
      cancelled = true
    }
  }, [recordId, objectName])

  if (!badge) return null

  const className =
    badge.variant === 'overdue'
      ? 'process-badge process-badge--overdue'
      : `process-badge process-badge--${badge.variant}`

  return <span className={className}>{t(badge.labelKey)}</span>
}
