import { useState, useEffect } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useMutation } from '@apollo/client/react'
import { client } from '../graphql/client'
import RecordForm from '../components/RecordForm'
import RelatedRecords from '../components/RelatedRecords'
import RelatedEmails from '../components/RelatedEmails'
import ActivityTimeline from '../components/ActivityTimeline'
import { snakeToLabel, pluralToSingular } from '../utils/strings'
import { useLocale } from '../hooks/useLocale'
import { useAuth } from '../hooks/useAuth'
import ApprovalBanner from '../components/ApprovalBanner'
import ProcessBadge from '../components/ProcessBadge'

export default function RecordDetailPage() {
  const { singular, id } = useParams<{ singular: string; id: string }>()
  const navigate = useNavigate()
  const { t } = useLocale()
  const { user } = useAuth()
  const userRole = user?.role || 'admin'
  const canEdit = userRole !== 'viewer'
  const canDelete = userRole === 'admin' || userRole === 'manager'
  const [record, setRecord] = useState<Record<string, unknown> | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  const cap = capitalize(singular || '')

  // Fetch single record
  useEffect(() => {
    if (!singular || !id) return
    setLoading(true)

    // Query by singular name with filter — backend returns {singular: {fields}}
    const findQuery = gql`
      query($filter: ${cap}FilterInput!) {
        ${singular}(filter: $filter)
      }
    `

    client.query({
      query: findQuery,
      variables: { filter: { id: { eq: id } } },
      fetchPolicy: 'network-only'
    })
      .then(({ data }) => {
        const rec = data?.[singular!] || null
        setRecord(rec)
        if (!rec) setError(t('record_not_found'))
      })
      .catch(err => setError(err.message))
      .finally(() => setLoading(false))
  }, [singular, id])

  // Update mutation
  const updateMutation = gql`
    mutation($id: UUID!, $data: ${cap}UpdateInput!) {
      update${cap}(id: $id, data: $data)
    }
  `

  const deleteMutation = gql`
    mutation($id: UUID!) {
      delete${cap}(id: $id)
    }
  `

  const [doUpdate] = useMutation(updateMutation, { client })
  const [doDelete] = useMutation(deleteMutation, { client })

  if (loading) return <div className="page-loading">{t('loading')}</div>
  if (error) return <div className="error-msg">{error}</div>
  if (!record) return <div className="error-msg">{t('record_not_found')}</div>

  const SYSTEM_FIELDS = ['__typename', 'id', 'created_at', 'updated_at', 'deleted_at', 'position', 'search_vector']
  const editableFields = Object.keys(record)
    .filter(k => !SYSTEM_FIELDS.includes(k))
    .map(k => ({ name: k, label: snakeToLabel(k) }))

  const editableValues: Record<string, string> = {}
  for (const f of editableFields) {
    const val = record[f.name]
    editableValues[f.name] = val === null || val === undefined ? '' :
      typeof val === 'object' ? JSON.stringify(val) : String(val)
  }

  const handleSave = async (values: Record<string, string>) => {
    setSaving(true)
    try {
      const data: Record<string, string> = {}
      for (const [k, v] of Object.entries(values)) {
        if (v !== editableValues[k]) {
          data[k] = v
        }
      }
      if (Object.keys(data).length > 0) {
        await doUpdate({ variables: { id, data } })
      }
      navigate(-1)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : t('save_failed')
      setError(msg)
    } finally {
      setSaving(false)
    }
  }

  const handleDelete = async () => {
    if (!confirm(t('confirm_delete'))) return
    try {
      await doDelete({ variables: { id } })
      navigate(-1)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : t('delete_failed')
      setError(msg)
    }
  }

  return (
    <div className="record-detail">
      <div className="record-detail-header">
        <button className="btn btn-ghost" onClick={() => navigate(-1)}>{t('back')}</button>
        <h2>{cap}: {String(record.name || record.name_first_name || record.title || record.id)}</h2>
        {canDelete && (
          <button className="btn btn-danger" onClick={handleDelete}>{t('delete')}</button>
        )}
      </div>

      <div className="detail-meta">
        <span><strong>{t('id_label')}:</strong> {String(record.id)}</span>
        {record.createdAt && <span><strong>{t('created_label')}:</strong> {String(record.createdAt)}</span>}
      </div>

      <ApprovalBanner recordId={id || ''} objectName={singular || ''} />

      <div style={{ marginBottom: 8 }}>
        <ProcessBadge recordId={id || ''} objectName={singular || ''} />
      </div>

      <div className="record-detail-columns">
        <div className="record-detail-main">
          <div className="detail-form-wrap">
            {canEdit ? (
              <RecordForm
                fields={editableFields}
                values={editableValues}
                onSubmit={handleSave}
                submitLabel={saving ? t('saving') : t('save_changes')}
              />
            ) : (
              <RecordForm
                fields={editableFields}
                values={editableValues}
                onSubmit={() => Promise.resolve()}
                submitLabel=""
              />
            )}
          </div>
        </div>

        <div className="record-detail-sidebar">
          <RelatedRecords singular={singular || ''} recordId={id || ''} />
          <RelatedEmails singular={singular || ''} recordId={id || ''} />
          <ActivityTimeline singular={singular || ''} recordId={id || ''} />
        </div>
      </div>
    </div>
  )
}

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1)
}
