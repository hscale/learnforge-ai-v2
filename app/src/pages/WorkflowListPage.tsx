import { useState, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { IconBolt, IconPlus, IconTrash, IconPlayerPlay, IconPlayerPause, IconCopy } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'
import { metaClient } from '../graphql/client'
import { gql } from '@apollo/client'

interface WorkflowEntry {
  id: string
  name: string
  status: string
  triggerType?: string
  version: number
  updatedAt: string
}

const LIST_WORKFLOWS = gql`
  query { workflows {
    id name status triggerType version updatedAt
  } }
`

const DELETE_WORKFLOW = gql`
  mutation($id: String!) { deleteWorkflow(id: $id) { id } }
`

const UPDATE_WORKFLOW = gql`
  mutation($id: String!, $input: UpdateWorkflowInput!) { updateWorkflow(id: $id, input: $input) {
    id status
  } }
`

const CREATE_WORKFLOW = gql`
  mutation($input: CreateWorkflowInput!) { createWorkflow(input: $input) { id } }
`

const STATUS_COLORS: Record<string, { bg: string; text: string }> = {
  draft: { bg: 'var(--neutral-bg, #f1f5f9)', text: 'var(--neutral-text, #64748b)' },
  active: { bg: 'var(--success-bg, #dcfce7)', text: 'var(--success-text, #16a34a)' },
  paused: { bg: 'var(--warning-bg, #fef3c7)', text: 'var(--warning-text, #d97706)' },
  archived: { bg: 'var(--error-bg, #fef2f2)', text: 'var(--error-text, #dc2626)' },
}

const TRIGGER_LABELS: Record<string, string> = {
  recordCreated: 'Record Created',
  recordUpdated: 'Record Updated',
  recordDeleted: 'Record Deleted',
  fieldChanged: 'Field Changed',
  stageChanged: 'Stage Changed',
  scheduled: 'Scheduled',
  manual: 'Manual',
  'crm.stageChanged': 'Deal Stage Changed',
  'crm.newLead': 'New Lead',
}

export default function WorkflowListPage() {
  const navigate = useNavigate()
  const { t } = useLocale()
  const [workflows, setWorkflows] = useState<WorkflowEntry[]>([])
  const [loading, setLoading] = useState(true)

  const loadWorkflows = useCallback(() => {
    setLoading(true)
    metaClient
      .query({ query: LIST_WORKFLOWS, fetchPolicy: 'network-only' })
      .then(({ data }) => {
        setWorkflows(data?.workflows || [])
      })
      .catch((err) => {
        console.error('Failed to load workflows:', err)
        // Fallback: try localStorage for backward compat
        try {
          const indexStr = localStorage.getItem('bpms_workflows') || '[]'
          const legacy = JSON.parse(indexStr) as Array<{ id: string; name: string; updatedAt: string }>
          setWorkflows(legacy.map(w => ({ ...w, status: 'draft', version: 1 })))
        } catch { setWorkflows([]) }
      })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => { loadWorkflows() }, [loadWorkflows])

  const handleDelete = async (id: string) => {
    if (!confirm('Delete this workflow?')) return
    try {
      await metaClient.mutate({ mutation: DELETE_WORKFLOW, variables: { id } })
      setWorkflows(prev => prev.filter(w => w.id !== id))
    } catch (err) {
      console.error('Failed to delete:', err)
      // Fallback localStorage cleanup
      localStorage.removeItem(`bpms_workflow_${id}`)
      setWorkflows(prev => prev.filter(w => w.id !== id))
    }
  }

  const handleToggleStatus = async (id: string, currentStatus: string) => {
    const newStatus = currentStatus === 'active' ? 'paused' : 'active'
    try {
      await metaClient.mutate({
        mutation: UPDATE_WORKFLOW,
        variables: { id, input: { status: newStatus } },
      })
      setWorkflows(prev => prev.map(w => w.id === id ? { ...w, status: newStatus } : w))
    } catch (err) {
      console.error('Failed to toggle status:', err)
    }
  }

  const handleDuplicate = async (wf: WorkflowEntry) => {
    try {
      const { data } = await metaClient.mutate({
        mutation: CREATE_WORKFLOW,
        variables: {
          input: { name: `${wf.name} (copy)` },
        },
      })
      if (data?.createWorkflow?.id) {
        navigate(`/workflows/${data.createWorkflow.id}`)
      }
    } catch (err) {
      console.error('Failed to duplicate:', err)
    }
  }

  return (
    <div style={{ padding: '16px 24px', maxWidth: 960 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
        <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0, display: 'flex', alignItems: 'center', gap: 8 }}>
          <IconBolt size={20} stroke={1.5} /> {t('workflows')}
        </h2>
        <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 16px', display: 'flex', alignItems: 'center', gap: 6 }} onClick={() => navigate('/workflows/new')}>
          <IconPlus size={14} stroke={2} /> {t('new_workflow')}
        </button>
      </div>

      <p style={{ fontSize: 13, color: 'var(--text-light)', marginBottom: 16 }}>
        {loading ? 'Loading...' : `${workflows.length} workflow${workflows.length !== 1 ? 's' : ''}`}
      </p>

      {!loading && workflows.length === 0 ? (
        <div className="empty-state">No workflows yet. Click "New Workflow" to create your first automation.</div>
      ) : (
        <div style={{ border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr style={{ background: 'var(--bg-sidebar)', borderBottom: '1px solid var(--border)' }}>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>Name</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>Status</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>Trigger</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>Last Updated</th>
                <th style={{ width: 120 }}></th>
              </tr>
            </thead>
            <tbody>
              {workflows.map(w => {
                const sc = STATUS_COLORS[w.status] || STATUS_COLORS.draft
                return (
                  <tr key={w.id} style={{ borderBottom: '1px solid var(--border)', cursor: 'pointer' }} className="clickable-row" onClick={() => navigate(`/workflows/${w.id}`)}>
                    <td style={{ padding: '10px 12px', fontSize: 13 }}>
                      <IconBolt size={14} stroke={1.5} style={{ color: 'var(--warning-text)', marginRight: 8, verticalAlign: 'middle' }} />
                      {w.name || 'Untitled'}
                    </td>
                    <td style={{ padding: '10px 12px' }}>
                      <span style={{
                        padding: '2px 8px', borderRadius: 10, fontSize: 11, fontWeight: 600,
                        background: sc.bg, color: sc.text, textTransform: 'uppercase',
                      }}>
                        {w.status}
                      </span>
                    </td>
                    <td style={{ padding: '10px 12px', fontSize: 12, color: 'var(--text-light)' }}>
                      {w.triggerType ? (TRIGGER_LABELS[w.triggerType] || w.triggerType) : '—'}
                    </td>
                    <td style={{ padding: '10px 12px', fontSize: 12, color: 'var(--text-light)' }}>
                      {w.updatedAt ? new Date(w.updatedAt).toLocaleString() : '—'}
                    </td>
                    <td style={{ padding: '10px 12px', display: 'flex', gap: 2 }}>
                      <button
                        className="btn btn-ghost"
                        style={{ padding: 4 }}
                        title={w.status === 'active' ? 'Pause' : 'Activate'}
                        onClick={e => { e.stopPropagation(); handleToggleStatus(w.id, w.status) }}
                      >
                        {w.status === 'active'
                          ? <IconPlayerPause size={14} stroke={1.5} style={{ color: 'var(--warning-text)' }} />
                          : <IconPlayerPlay size={14} stroke={1.5} style={{ color: 'var(--success-text)' }} />}
                      </button>
                      <button className="btn btn-ghost" style={{ padding: 4 }} title="Duplicate" onClick={e => { e.stopPropagation(); handleDuplicate(w) }}>
                        <IconCopy size={14} stroke={1.5} style={{ color: 'var(--text-light)' }} />
                      </button>
                      <button className="btn btn-ghost" style={{ padding: 4 }} title="Delete" onClick={e => { e.stopPropagation(); handleDelete(w.id) }}>
                        <IconTrash size={14} stroke={1.5} style={{ color: 'var(--border)' }} />
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
