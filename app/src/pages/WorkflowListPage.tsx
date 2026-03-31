import { useState, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { IconBolt, IconPlus, IconTrash, IconPlayerPlay, IconPlayerPause, IconCopy } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'
import { STATUS_COLORS } from '../workflow/constants'
import * as workflowApi from '../workflow/api'

interface WorkflowEntry {
  id: string
  name: string
  status: string
  triggerType?: string
  version: number
  updatedAt: string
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
    workflowApi.listWorkflows()
      .then((data) => setWorkflows(data as WorkflowEntry[]))
      .catch((err) => {
        console.error('Failed to load workflows:', err)
        setWorkflows([])
      })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => { loadWorkflows() }, [loadWorkflows])

  const handleDelete = async (id: string) => {
    if (!confirm(t('confirm_delete_workflow'))) return
    try {
      await workflowApi.deleteWorkflow(id)
      setWorkflows(prev => prev.filter(w => w.id !== id))
    } catch (err) {
      console.error('Failed to delete:', err)
    }
  }

  const handleToggleStatus = async (id: string, currentStatus: string) => {
    const newStatus = currentStatus === 'active' ? 'paused' : 'active'
    try {
      await workflowApi.updateWorkflow(id, { status: newStatus })
      setWorkflows(prev => prev.map(w => w.id === id ? { ...w, status: newStatus } : w))
    } catch (err) {
      console.error('Failed to toggle status:', err)
    }
  }

  const handleDuplicate = async (wf: WorkflowEntry) => {
    try {
      const result = await workflowApi.createWorkflow({ name: `${wf.name} (copy)` })
      if (result?.id) navigate(`/workflows/${result.id}`)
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
        {loading ? t('loading') : `${workflows.length} workflow${workflows.length !== 1 ? 's' : ''}`}
      </p>

      {!loading && workflows.length === 0 ? (
        <div className="empty-state">{t('no_workflows')}</div>
      ) : (
        <div style={{ border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr style={{ background: 'var(--bg-sidebar)', borderBottom: '1px solid var(--border)' }}>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>{t('name_col')}</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>{t('status_col')}</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>{t('trigger_col')}</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>{t('last_updated_col')}</th>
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
                      {w.name || t('untitled')}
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
                        title={w.status === 'active' ? t('pause_workflow') : t('activate_workflow')}
                        onClick={e => { e.stopPropagation(); handleToggleStatus(w.id, w.status) }}
                      >
                        {w.status === 'active'
                          ? <IconPlayerPause size={14} stroke={1.5} style={{ color: 'var(--warning-text)' }} />
                          : <IconPlayerPlay size={14} stroke={1.5} style={{ color: 'var(--success-text)' }} />}
                      </button>
                      <button className="btn btn-ghost" style={{ padding: 4 }} title={t('duplicate_workflow')} onClick={e => { e.stopPropagation(); handleDuplicate(w) }}>
                        <IconCopy size={14} stroke={1.5} style={{ color: 'var(--text-light)' }} />
                      </button>
                      <button className="btn btn-ghost" style={{ padding: 4 }} title={t('delete_workflow')} onClick={e => { e.stopPropagation(); handleDelete(w.id) }}>
                        <IconTrash size={14} stroke={1.5} style={{ color: 'var(--danger, #ef4444)' }} />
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
