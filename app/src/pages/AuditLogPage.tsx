import { useState, useCallback } from 'react'
import { gql } from '@apollo/client'
import { useQuery } from '@apollo/client/react'
import { client } from '../graphql/client'
import { useLocale } from '../hooks/useLocale'

const AUDIT_LOG_QUERY = gql`
  query($actionType: String, $targetType: String, $limit: Int, $offset: Int) {
    auditLog(actionType: $actionType, targetType: $targetType, limit: $limit, offset: $offset) {
      totalCount
      edges {
        node {
          id
          actorId
          actorName
          actionType
          targetType
          targetId
          targetName
          changes
          createdAt
        }
      }
    }
  }
`

const PAGE_SIZE = 50

const ACTION_TYPES = ['', 'create', 'update', 'delete', 'approve', 'reject', 'workflow_start', 'workflow_complete']

function formatTimestamp(ts: string): string {
  if (!ts) return ''
  const d = new Date(ts)
  return d.toLocaleString()
}

function ActionBadge({ action }: { action: string }) {
  const colorMap: Record<string, { bg: string; text: string }> = {
    create: { bg: 'var(--success-bg)', text: 'var(--success-text)' },
    update: { bg: 'var(--info-bg)', text: 'var(--info-text)' },
    delete: { bg: 'var(--error-bg)', text: 'var(--error-text)' },
    approve: { bg: 'var(--success-bg)', text: 'var(--success-text)' },
    reject: { bg: 'var(--error-bg)', text: 'var(--error-text)' },
    workflow_start: { bg: 'var(--purple-bg)', text: 'var(--purple-text)' },
    workflow_complete: { bg: 'var(--neutral-bg)', text: 'var(--neutral-text)' },
  }
  const style = colorMap[action] || { bg: 'var(--neutral-bg)', text: 'var(--neutral-text)' }
  return (
    <span style={{
      display: 'inline-block',
      padding: '2px 8px',
      borderRadius: 10,
      fontSize: 11,
      fontWeight: 500,
      background: style.bg,
      color: style.text,
    }}>
      {action}
    </span>
  )
}

function ChangesCell({ changes }: { changes: Record<string, unknown> | null }) {
  if (!changes || Object.keys(changes).length === 0) return <span style={{ color: 'var(--text-light)' }}>--</span>

  const entries = Object.entries(changes).slice(0, 5) // limit display
  return (
    <div className="audit-changes">
      {entries.map(([key, val]) => {
        if (val && typeof val === 'object' && 'from' in (val as Record<string, unknown>) && 'to' in (val as Record<string, unknown>)) {
          const diff = val as { from: unknown; to: unknown }
          return (
            <div key={key}>
              <span className="audit-change-field">{key}: </span>
              <span className="audit-change-from">{String(diff.from ?? '')}</span>
              {' \u2192 '}
              <span className="audit-change-to">{String(diff.to ?? '')}</span>
            </div>
          )
        }
        return (
          <div key={key}>
            <span className="audit-change-field">{key}: </span>
            <span>{typeof val === 'object' ? JSON.stringify(val) : String(val ?? '')}</span>
          </div>
        )
      })}
      {Object.keys(changes).length > 5 && (
        <div style={{ color: 'var(--text-light)', fontStyle: 'italic' }}>+{Object.keys(changes).length - 5} more</div>
      )}
    </div>
  )
}

export default function AuditLogPage() {
  const { t } = useLocale()
  const [actionFilter, setActionFilter] = useState('')
  const [targetFilter, setTargetFilter] = useState('')
  const [page, setPage] = useState(0)

  const variables: Record<string, unknown> = {
    limit: PAGE_SIZE,
    offset: page * PAGE_SIZE,
  }
  if (actionFilter) variables.actionType = actionFilter
  if (targetFilter) variables.targetType = targetFilter

  const { data, loading, error } = useQuery(AUDIT_LOG_QUERY, {
    client,
    variables,
    fetchPolicy: 'network-only',
  })

  const totalCount = data?.auditLog?.totalCount ?? 0
  const entries = (data?.auditLog?.edges || []).map(
    (e: { node: Record<string, unknown> }) => e.node,
  )
  const totalPages = Math.ceil(totalCount / PAGE_SIZE)

  const handleFilterChange = useCallback(() => {
    setPage(0)
  }, [])

  return (
    <div className="audit-page">
      <h2 style={{ fontSize: 20, fontWeight: 600, marginBottom: 16 }}>{t('audit_log')}</h2>

      <div className="audit-filters">
        <select
          value={actionFilter}
          onChange={e => { setActionFilter(e.target.value); handleFilterChange() }}
        >
          <option value="">{t('audit_action')}: All</option>
          {ACTION_TYPES.filter(Boolean).map(a => (
            <option key={a} value={a}>{a}</option>
          ))}
        </select>
        <input
          type="text"
          placeholder={t('audit_target') + '...'}
          value={targetFilter}
          onChange={e => { setTargetFilter(e.target.value); handleFilterChange() }}
        />
      </div>

      {loading && <div className="page-loading">{t('loading')}</div>}
      {error && <div className="error-msg">{error.message}</div>}

      {!loading && entries.length === 0 && (
        <div className="empty-state">{t('no_audit_entries')}</div>
      )}

      {entries.length > 0 && (
        <>
          <table className="audit-table">
            <thead>
              <tr>
                <th>{t('audit_timestamp')}</th>
                <th>{t('audit_user')}</th>
                <th>{t('audit_action')}</th>
                <th>{t('audit_target')}</th>
                <th>{t('audit_changes')}</th>
              </tr>
            </thead>
            <tbody>
              {entries.map((entry: Record<string, unknown>) => (
                <tr key={entry.id as string}>
                  <td style={{ whiteSpace: 'nowrap' }}>{formatTimestamp(entry.createdAt as string)}</td>
                  <td>{(entry.actorName as string) || 'System'}</td>
                  <td><ActionBadge action={entry.actionType as string} /></td>
                  <td>
                    <span style={{ fontWeight: 500 }}>{entry.targetType as string}</span>
                    {entry.targetName && (
                      <span style={{ color: 'var(--text-light)', marginLeft: 4 }}>({entry.targetName as string})</span>
                    )}
                  </td>
                  <td><ChangesCell changes={entry.changes as Record<string, unknown> | null} /></td>
                </tr>
              ))}
            </tbody>
          </table>

          {totalPages > 1 && (
            <div className="audit-pagination">
              <button
                className="btn btn-ghost btn-sm"
                disabled={page === 0}
                onClick={() => setPage(p => p - 1)}
              >
                &laquo; Prev
              </button>
              <span style={{ fontSize: 12, color: 'var(--text-light)', padding: '4px 8px' }}>
                {page + 1} / {totalPages} ({totalCount} {t('record')}{totalCount !== 1 ? 's' : ''})
              </span>
              <button
                className="btn btn-ghost btn-sm"
                disabled={page >= totalPages - 1}
                onClick={() => setPage(p => p + 1)}
              >
                Next &raquo;
              </button>
            </div>
          )}
        </>
      )}
    </div>
  )
}
