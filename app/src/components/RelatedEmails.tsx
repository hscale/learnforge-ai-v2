/**
 * RelatedEmails — shows email threads linked to a CRM Person, Company, or Opportunity.
 *
 * Queries the metadata-generated `emailThreads` connection filtered by the
 * relation id matching the currently-viewed record. Each row deep-links to
 * the Mail page with the thread selected.
 *
 * Safe to render on any detail page: if the email module is not installed,
 * the GraphQL error is swallowed and the section collapses to empty.
 */
import { gql } from '@apollo/client'
import { useQuery } from '@apollo/client/react'
import { useNavigate } from 'react-router-dom'
import { IconMail } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

const LIST_RELATED_THREADS = gql`
  query RelatedEmailThreads($personId: UUID, $companyId: UUID, $opportunityId: UUID) {
    emailThreads(
      filter: {
        or: [
          { personId: { eq: $personId } }
          { companyId: { eq: $companyId } }
          { opportunityId: { eq: $opportunityId } }
        ]
      }
      orderBy: { lastMessageAt: DescNullsLast }
      first: 20
    ) {
      edges {
        node {
          id
          subject
          lastMessageAt
          messageCount
          state
        }
      }
      totalCount
    }
  }
`

interface ThreadEdge {
  node: {
    id: string
    subject: string | null
    lastMessageAt: string | null
    messageCount: number | null
    state: string | null
  }
}

export default function RelatedEmails({ singular, recordId }: { singular: string; recordId: string }) {
  const navigate = useNavigate()
  const { t } = useLocale()

  // Only three CRM objects have an `emailsSection` — on everything else this
  // component renders nothing.
  const isSupported = singular === 'person' || singular === 'company' || singular === 'opportunity'

  const variables: Record<string, string | null> = {
    personId: singular === 'person' ? recordId : null,
    companyId: singular === 'company' ? recordId : null,
    opportunityId: singular === 'opportunity' ? recordId : null,
  }

  const { data, error } = useQuery<{ emailThreads: { edges: ThreadEdge[]; totalCount: number } }>(
    LIST_RELATED_THREADS,
    {
      variables,
      skip: !isSupported || !recordId,
      errorPolicy: 'all',
    },
  )

  if (!isSupported) return null
  // Email module not installed → silently collapse
  if (error && /emailThreads/.test(error.message || '')) return null

  const threads = data?.emailThreads?.edges?.map((e) => e.node) ?? []

  return (
    <div
      style={{
        background: 'var(--bg-card)',
        border: '1px solid var(--border)',
        borderRadius: 8,
        padding: 16,
        marginBottom: 16,
      }}
    >
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 8,
          marginBottom: 12,
          fontSize: 13,
          fontWeight: 600,
          color: 'var(--text-heading)',
        }}
      >
        <IconMail size={14} style={{ color: 'var(--text-light)' }} />
        {t('related_emails')}
        {threads.length > 0 && (
          <span style={{ color: 'var(--text-light)', fontWeight: 400 }}>({threads.length})</span>
        )}
      </div>
      {threads.length === 0 ? (
        <div style={{ fontSize: 12, color: 'var(--text-light)' }}>{t('no_related_emails')}</div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          {threads.map((th) => (
            <button
              key={th.id}
              onClick={() => navigate(`/mail/inbox/${th.id}`)}
              style={{
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'flex-start',
                gap: 2,
                padding: '8px 10px',
                background: 'transparent',
                border: '1px solid var(--border)',
                borderRadius: 6,
                cursor: 'pointer',
                textAlign: 'left',
                color: 'var(--text)',
              }}
            >
              <div
                style={{
                  fontSize: 12,
                  fontWeight: 600,
                  color: 'var(--text-heading)',
                  maxWidth: '100%',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                {th.subject || t('no_subject')}
              </div>
              <div style={{ fontSize: 11, color: 'var(--text-light)' }}>
                {th.messageCount ?? 0} {t('messages')}
                {th.lastMessageAt && ' · ' + new Date(th.lastMessageAt).toLocaleDateString()}
              </div>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
