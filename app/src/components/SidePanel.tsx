import { useState, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { client, metaClient } from '../graphql/client'
import { snakeToLabel, camelToSnake } from '../utils/strings'
import EditableCell, { type RelationTarget } from './EditableCell'
import RelatedRecords from './RelatedRecords'
import ActivityTimeline from './ActivityTimeline'
import { IconX, IconExternalLink } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'
import { useToast } from './Toast'

interface SidePanelProps {
  singular: string
  recordId: string
  onClose: () => void
  onRecordUpdated?: () => void
}

const SYSTEM_FIELDS = ['__typename', 'id', 'created_at', 'updated_at', 'deleted_at', 'position', 'search_vector']
// Field types that render badly in a narrow side-panel cell. JSON blobs in
// particular can be tens of kilobytes — they're shown via object-specific
// preview blocks (e.g. CoursePreview) instead of a raw text dump.
const HIDDEN_FIELD_TYPES = new Set(['JSON'])

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9093'

// Resolve a generated-asset path (`/uploads/...`) to an absolute URL on the
// API origin, since uploads are only served from the backend host.
function mediaURL(u?: string): string {
  if (!u) return ''
  if (u.startsWith('http://') || u.startsWith('https://') || u.startsWith('blob:') || u.startsWith('data:')) return u
  return `${API_URL}${u.startsWith('/') ? '' : '/'}${u}`
}

const OBJECTS_QUERY = gql`
  query {
    objects {
      edges {
        node {
          nameSingular
          labelField
          fields {
            edges {
              node { name type options relationDefinition }
            }
          }
        }
      }
    }
  }
`

export default function SidePanel({ singular, recordId, onClose, onRecordUpdated }: SidePanelProps) {
  const navigate = useNavigate()
  const { t } = useLocale()
  const toast = useToast()
  const [record, setRecord] = useState<Record<string, unknown> | null>(null)
  const [loading, setLoading] = useState(true)
  const [activeTab, setActiveTab] = useState('home')
  const [fieldMeta, setFieldMeta] = useState<Record<string, { type: string; options?: string[]; relationTarget?: RelationTarget }>>({})

  const cap = singular.charAt(0).toUpperCase() + singular.slice(1)

  // Fetch record
  const fetchRecord = useCallback(() => {
    setLoading(true)
    const query = gql`
      query($filter: ${cap}FilterInput!) {
        ${singular}(filter: $filter)
      }
    `
    client.query({
      query,
      variables: { filter: { id: { eq: recordId } } },
      fetchPolicy: 'network-only',
    })
      .then(({ data }) => setRecord(data?.[singular] || null))
      .catch(() => setRecord(null))
      .finally(() => setLoading(false))
  }, [singular, recordId, cap])

  useEffect(() => { fetchRecord() }, [fetchRecord])

  // Fetch field metadata for type-aware editing
  useEffect(() => {
    metaClient.query({ query: OBJECTS_QUERY, fetchPolicy: 'cache-first' })
      .then(({ data }) => {
        const allObjects = data?.objects?.edges || []
        const obj = allObjects.find(
          (e: { node: { nameSingular: string } }) => e.node.nameSingular === singular
        )?.node
        if (obj) {
          const map: Record<string, { type: string; options?: string[]; relationTarget?: RelationTarget }> = {}
          for (const e of obj.fields.edges) {
            const f = e.node
            const snakeKey = camelToSnake(f.name)
            const opts = f.options && Array.isArray(f.options.values) ? f.options.values : undefined
            let relationTarget: RelationTarget | undefined
            if (f.type === 'RELATION' && f.relationDefinition?.targetObject) {
              const tgt = f.relationDefinition.targetObject
              relationTarget = {
                singular: tgt.nameSingular,
                plural: tgt.namePlural,
                labelField: tgt.labelField || 'name',
              }
            }
            map[snakeKey] = { type: f.type, options: opts, relationTarget }
            map[f.name] = { type: f.type, options: opts, relationTarget }
          }
          setFieldMeta(map)
        }
      })
  }, [singular])

  // Update mutation
  const handleFieldSave = async (fieldName: string, value: unknown) => {
    const mutation = gql`
      mutation($id: UUID!, $data: ${cap}UpdateInput!) {
        update${cap}(id: $id, data: $data)
      }
    `
    try {
      await client.mutate({ mutation, variables: { id: recordId, data: { [fieldName]: value ?? null } } })
      fetchRecord()
      onRecordUpdated?.()
      toast.success(t('update_saved') || 'Saved')
    } catch (err) {
      console.error('Failed to update field:', err)
      toast.error(t('update_failed') || 'Failed to save')
    }
  }

  const recordName = record
    ? String(record.name || record.name_first_name || record.title || recordId.slice(0, 8))
    : ''

  const fields = record
    ? Object.entries(record).filter(([k]) => {
        if (SYSTEM_FIELDS.includes(k)) return false
        const t = fieldMeta[k]?.type
        if (t && HIDDEN_FIELD_TYPES.has(t)) return false
        return true
      })
    : []

  // Parse the embedded courseJson once. For non-course objects this is a no-op.
  const coursePreview = parseCoursePreview(singular, record)
  const detailHref = singular === 'course'
    ? `/learnforge/course/${recordId}`
    : `/object/${singular}/${recordId}`

  return (
    <div className="side-panel">
      {/* Header */}
      <div className="side-panel-header">
        <button className="side-panel-close" onClick={onClose}>
          <IconX size={16} stroke={2} />
        </button>
        <div className="side-panel-title">
          <span className="side-panel-icon" style={{
            background: 'var(--border)',
            width: 24, height: 24, borderRadius: 4,
            display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
            fontSize: 12, fontWeight: 600,
          }}>
            {recordName.charAt(0).toUpperCase()}
          </span>
          <span className="side-panel-name">{recordName}</span>
        </div>
        <span className="side-panel-meta">
          {record?.created_at ? `${t('created_label')} ${formatTimeAgo(record.created_at as string, t)}` : ''}
        </span>
      </div>

      {/* Tabs */}
      <div className="side-panel-tabs">
        <button
          className={`side-panel-tab${activeTab === 'home' ? ' active' : ''}`}
          onClick={() => setActiveTab('home')}
        >
          {t('home')}
        </button>
        <button
          className={`side-panel-tab${activeTab === 'timeline' ? ' active' : ''}`}
          onClick={() => setActiveTab('timeline')}
        >
          {t('timeline')}
        </button>
      </div>

      {/* Content */}
      <div className="side-panel-content">
        {loading && <div style={{ padding: 16, color: 'var(--text-light)' }}>{t('loading')}</div>}

        {!loading && record && activeTab === 'home' && (
          <>
            {coursePreview && (
              <CoursePreview preview={coursePreview} onOpen={() => navigate(detailHref)} />
            )}
            <div className="side-panel-section">
              <div className="side-panel-section-title">{t('fields')}</div>
              <div className="side-panel-fields">
                {fields.map(([key, val]) => {
                  const meta = fieldMeta[key]
                  return (
                    <div className="side-panel-field" key={key}>
                      <span className="side-panel-field-label">{snakeToLabel(key)}</span>
                      <span className="side-panel-field-value">
                        <EditableCell
                          value={val}
                          fieldType={meta?.type || 'TEXT'}
                          fieldName={key}
                          options={meta?.options}
                          relationTarget={meta?.relationTarget}
                          onSave={(newVal) => handleFieldSave(key, newVal)}
                        />
                      </span>
                    </div>
                  )
                })}
              </div>
            </div>

            <RelatedRecords singular={singular} recordId={recordId} />
          </>
        )}

        {!loading && activeTab === 'timeline' && (
          <ActivityTimeline singular={singular} recordId={recordId} />
        )}
      </div>

      {/* Footer */}
      <div className="side-panel-footer">
        <button
          className="btn btn-ghost"
          style={{ fontSize: 12, display: 'flex', alignItems: 'center', gap: 4 }}
          onClick={() => navigate(detailHref)}
        >
          <IconExternalLink size={14} stroke={1.5} />
          {t('open')}
        </button>
      </div>
    </div>
  )
}

// ─── Course Preview ────────────────────────────────────────
// Object-aware preview block shown inside the side panel for `course` records.
// Replaces the raw JSON dump of the courseJson field with a real visual: the
// AI-generated intro hero, key stats, and the lesson list — and a primary CTA that
// jumps to the full /learnforge/course/{id} reader.

interface CoursePreviewData {
  title?: string
  description?: string
  language?: string
  totalLessons?: number
  estimatedDurationMinutes?: number
  introVideoUrl?: string
  glossaryCount?: number
  lessonTitles: string[]
}

function parseCoursePreview(singular: string, record: Record<string, unknown> | null): CoursePreviewData | null {
  if (singular !== 'course' || !record) return null
  const raw = record.course_json ?? record.courseJson
  if (!raw) return null
  let parsed: Record<string, unknown> | null = null
  if (typeof raw === 'string') {
    try { parsed = JSON.parse(raw) } catch { return null }
  } else if (typeof raw === 'object') {
    parsed = raw as Record<string, unknown>
  }
  if (!parsed) return null
  const lessons = Array.isArray(parsed.lessons) ? (parsed.lessons as Array<{ title?: string }>) : []
  const glossary = Array.isArray(parsed.glossary) ? (parsed.glossary as unknown[]) : []
  return {
    title: typeof parsed.title === 'string' ? parsed.title : undefined,
    description: typeof parsed.description === 'string' ? parsed.description : undefined,
    language: typeof parsed.language === 'string' ? parsed.language : undefined,
    totalLessons: typeof parsed.total_lessons === 'number' ? parsed.total_lessons : lessons.length || undefined,
    estimatedDurationMinutes: typeof parsed.estimated_duration_minutes === 'number' ? parsed.estimated_duration_minutes : undefined,
    introVideoUrl: typeof parsed.intro_video_url === 'string' ? parsed.intro_video_url : undefined,
    glossaryCount: glossary.length,
    lessonTitles: lessons.map(l => typeof l?.title === 'string' ? l.title : '').filter(Boolean),
  }
}

function CoursePreview({ preview, onOpen }: { preview: CoursePreviewData; onOpen: () => void }) {
  const heroSrc = preview.introVideoUrl ? mediaURL(preview.introVideoUrl) : ''
  return (
    <div className="side-panel-section" style={{ paddingBottom: 12 }}>
      {heroSrc && (
        <div
          style={{
            position: 'relative',
            borderRadius: 8,
            overflow: 'hidden',
            background: '#000',
            aspectRatio: '16 / 9',
            marginBottom: 12,
          }}
        >
          <video
            src={heroSrc}
            autoPlay
            muted
            loop
            playsInline
            style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
          />
          <span
            style={{
              position: 'absolute',
              top: 6,
              right: 6,
              padding: '2px 6px',
              fontSize: 9,
              fontWeight: 600,
              letterSpacing: '0.04em',
              textTransform: 'uppercase',
              borderRadius: 999,
              background: 'rgba(0,0,0,0.55)',
              color: '#fff',
              backdropFilter: 'blur(6px)',
            }}
          >
            AI Video
          </span>
        </div>
      )}

      {preview.description && (
        <p style={{ margin: '0 0 12px', fontSize: 13, lineHeight: 1.55, color: 'var(--text)' }}>
          {preview.description}
        </p>
      )}

      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, marginBottom: 12 }}>
        {typeof preview.totalLessons === 'number' && <Stat label={`${preview.totalLessons} lessons`} />}
        {typeof preview.estimatedDurationMinutes === 'number' && <Stat label={`${preview.estimatedDurationMinutes} min`} />}
        {typeof preview.glossaryCount === 'number' && preview.glossaryCount > 0 && <Stat label={`${preview.glossaryCount} terms`} />}
        {preview.language && <Stat label={preview.language.toUpperCase()} />}
        <span
          style={{
            padding: '2px 8px',
            borderRadius: 999,
            fontSize: 11,
            fontWeight: 600,
            background: 'linear-gradient(90deg, #FF6A00, #C62828, #6A1B9A)',
            color: '#fff',
          }}
          title="Course generated by Qwen — outline, lessons, quizzes, glossary, summaries, illustrations, audio narration and intro video."
        >
          Powered by Qwen
        </span>
      </div>

      {preview.lessonTitles.length > 0 && (
        <div style={{ marginBottom: 12 }}>
          <div className="side-panel-section-title" style={{ marginBottom: 6 }}>Lessons</div>
          <ol style={{ margin: 0, paddingLeft: 18, fontSize: 12, lineHeight: 1.7, color: 'var(--text)' }}>
            {preview.lessonTitles.map((t, i) => (
              <li key={i} style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{t}</li>
            ))}
          </ol>
        </div>
      )}

      <button
        type="button"
        onClick={onOpen}
        style={{
          width: '100%',
          padding: '8px 12px',
          fontSize: 13,
          fontWeight: 600,
          borderRadius: 6,
          border: 'none',
          color: 'var(--text-on-primary, #fff)',
          background: 'var(--primary, #4f46e5)',
          cursor: 'pointer',
        }}
      >
        Open full course →
      </button>
    </div>
  )
}

function Stat({ label }: { label: string }) {
  return (
    <span
      style={{
        padding: '2px 8px',
        borderRadius: 999,
        fontSize: 11,
        fontWeight: 500,
        background: 'var(--bg-secondary, #f1f5f9)',
        color: 'var(--text, #475569)',
      }}
    >
      {label}
    </span>
  )
}

function formatTimeAgo(dateStr: string, t: (key: string) => string): string {
  const now = Date.now()
  const then = new Date(dateStr).getTime()
  const diff = now - then
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return t('time_just_now')
  if (mins < 60) return `${mins}${t('time_min_ago')}`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours}${t('time_hr_ago')}`
  const days = Math.floor(hours / 24)
  return `${days}${t('time_day_ago')}`
}
