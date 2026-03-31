import { useState, useEffect } from 'react'
import { gql } from '@apollo/client'
import { client } from '../graphql/client'
import { IconClock, IconNote, IconMail, IconPhone, IconCalendar } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

interface ActivityItem {
  id: string
  type: string
  title: string
  body: string
  created_at: string
}

interface Props {
  singular: string
  recordId: string
}

function getIcon(type: string) {
  switch (type.toLowerCase()) {
    case 'email': return <IconMail size={14} stroke={1.5} />
    case 'call': return <IconPhone size={14} stroke={1.5} />
    case 'meeting': return <IconCalendar size={14} stroke={1.5} />
    default: return <IconNote size={14} stroke={1.5} />
  }
}

export default function ActivityTimeline({ singular, recordId }: Props) {
  const { t } = useLocale()
  const [activities, setActivities] = useState<ActivityItem[]>([])
  const [loading, setLoading] = useState(true)
  const [newNote, setNewNote] = useState('')
  const [adding, setAdding] = useState(false)

  function formatDate(dateStr: string): string {
    try {
      const d = new Date(dateStr)
      const now = new Date()
      const diffMs = now.getTime() - d.getTime()
      const diffMin = Math.floor(diffMs / 60000)
      if (diffMin < 1) return t('time_just_now')
      if (diffMin < 60) return `${diffMin}${t('time_min_ago')}`
      const diffHr = Math.floor(diffMin / 60)
      if (diffHr < 24) return `${diffHr}${t('time_hr_ago')}`
      const diffDay = Math.floor(diffHr / 24)
      if (diffDay < 7) return `${diffDay}${t('time_day_ago')}`
      return d.toLocaleDateString()
    } catch {
      return dateStr
    }
  }

  // Fetch activities/notes related to this record
  useEffect(() => {
    const fetchActivities = async () => {
      setLoading(true)
      try {
        // Try fetching notes or activities linked to this record
        const q = gql`
          query($filter: NoteFilterInput) {
            note(filter: $filter, first: 20) {
              edges {
                node
              }
            }
          }
        `
        const filterField = singular + 'Id'
        const { data } = await client.query({
          query: q,
          variables: { filter: { [filterField]: { eq: recordId } } },
          fetchPolicy: 'network-only',
        })
        const edges = data?.note?.edges || []
        const items: ActivityItem[] = edges.map(
          (e: { node: Record<string, unknown> }) => ({
            id: e.node.id as string,
            type: (e.node.type as string) || 'note',
            title: String(e.node.title || e.node.subject || t('note_title')),
            body: String(e.node.body || ''),
            created_at: String(e.node.created_at || ''),
          })
        )
        setActivities(items)
      } catch {
        // Notes object may not exist, that's fine
        setActivities([])
      } finally {
        setLoading(false)
      }
    }
    fetchActivities()
  }, [singular, recordId])

  const handleAddNote = async () => {
    if (!newNote.trim()) return
    setAdding(true)
    try {
      const mutation = gql`
        mutation($data: NoteCreateInput!) {
          createNote(data: $data)
        }
      `
      const filterField = singular + 'Id'
      await client.mutate({
        mutation,
        variables: {
          data: {
            body: newNote.trim(),
            title: t('note_title'),
            [filterField]: recordId,
          },
        },
      })
      // Add to local state immediately
      setActivities(prev => [{
        id: `temp-${Date.now()}`,
        type: 'note',
        title: t('note_title'),
        body: newNote.trim(),
        created_at: new Date().toISOString(),
      }, ...prev])
      setNewNote('')
    } catch {
      // Note creation may fail if schema doesn't support it
    } finally {
      setAdding(false)
    }
  }

  return (
    <div className="activity-timeline-panel">
      <h3><IconClock size={16} stroke={1.5} /> {t('activity_title')}</h3>

      <div className="activity-add-note">
        <textarea
          placeholder={t('add_note_placeholder')}
          value={newNote}
          onChange={e => setNewNote(e.target.value)}
          rows={2}
        />
        <button
          className="btn btn-primary btn-sm"
          onClick={handleAddNote}
          disabled={adding || !newNote.trim()}
        >
          {adding ? t('adding') : t('add_note')}
        </button>
      </div>

      {loading && <div className="activity-loading">{t('loading_activity')}</div>}

      {!loading && activities.length === 0 && (
        <div className="activity-empty">{t('no_activity')}</div>
      )}

      {activities.length > 0 && (
        <div className="activity-list">
          {activities.map(a => (
            <div key={a.id} className="activity-item">
              <div className="activity-icon">{getIcon(a.type)}</div>
              <div className="activity-content">
                <div className="activity-header">
                  <span className="activity-title">{a.title}</span>
                  <span className="activity-time">{formatDate(a.created_at)}</span>
                </div>
                {a.body && <div className="activity-body">{a.body}</div>}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
