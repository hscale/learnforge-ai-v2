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
    ? Object.entries(record).filter(([k]) => !SYSTEM_FIELDS.includes(k))
    : []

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
          onClick={() => navigate(`/object/${singular}/${recordId}`)}
        >
          <IconExternalLink size={14} stroke={1.5} />
          {t('open')}
        </button>
      </div>
    </div>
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
