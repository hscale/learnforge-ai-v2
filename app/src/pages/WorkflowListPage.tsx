import { useState, useEffect, useCallback, useMemo } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { IconBolt, IconPlus, IconTrash, IconPlayerPlay, IconPlayerPause, IconCopy, IconFilter } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'
import { STATUS_COLORS } from '../workflow/constants'
import * as workflowApi from '../workflow/api'

interface WorkflowEntry {
  id: string
  name: string
  status: string
  triggerType?: string
  moduleName?: string
  version: number
  updatedAt: string
  createdBy?: string | null
}

function getTriggerLabels(t: (key: string) => string): Record<string, string> {
  return {
    recordCreated: t('trigger_record_created'),
    recordUpdated: t('trigger_record_updated'),
    recordDeleted: t('trigger_record_deleted'),
    fieldChanged: t('trigger_field_changed'),
    stageChanged: t('trigger_stage_changed'),
    scheduled: t('trigger_scheduled'),
    manual: t('trigger_manual'),
    'crm.stageChanged': t('trigger_deal_stage_changed'),
    'crm.newLead': t('trigger_new_lead'),
    'learnforge.courseRequested': 'Course Generation Requested',
    'learnforge.courseCompleted': 'Course Generation Completed',
  }
}

const MODULE_ORDER = ['learnforge', 'crm', 'hrm', 'project', 'finance', 'inventory', 'document', 'helpdesk', 'procurement', 'marketing']

export default function WorkflowListPage() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const { t } = useLocale()
  const triggerLabels = useMemo(() => getTriggerLabels(t), [t])
  const [workflows, setWorkflows] = useState<WorkflowEntry[]>([])
  const [loading, setLoading] = useState(true)

  const moduleFilter = searchParams.get('module') || ''

  const setModuleFilter = (mod: string) => {
    if (mod) {
      setSearchParams({ module: mod })
    } else {
      setSearchParams({})
    }
  }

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

  // Filter workflows by module
  const filtered = useMemo(() => {
    if (!moduleFilter) return workflows
    return workflows.filter(w => w.moduleName === moduleFilter)
  }, [workflows, moduleFilter])

  // Group filtered workflows by module
  const moduleGroups = useMemo(() => {
    const groups: Record<string, WorkflowEntry[]> = {}
    for (const wf of filtered) {
      const mod = wf.moduleName || '_unassigned'
      if (!groups[mod]) groups[mod] = []
      groups[mod].push(wf)
    }
    // Sort by predefined order, unknowns at end
    const sorted = MODULE_ORDER.filter(m => groups[m])
    const other = Object.keys(groups).filter(m => !MODULE_ORDER.includes(m))
    return [...sorted, ...other].map(m => ({ module: m, workflows: groups[m] }))
  }, [filtered])

  // Available modules for filter dropdown
  const availableModules = useMemo(() => {
    const mods = new Set<string>()
    for (const wf of workflows) {
      if (wf.moduleName) mods.add(wf.moduleName)
    }
    return MODULE_ORDER.filter(m => mods.has(m))
  }, [workflows])

  const renderRow = (w: WorkflowEntry) => {
    const sc = STATUS_COLORS[w.status] || STATUS_COLORS.draft
    return (
      <tr key={w.id} style={{ borderBottom: '1px solid var(--border)', cursor: 'pointer' }} className="clickable-row" onClick={() => navigate(`/workflows/${w.id}`)}>
        <td style={{ padding: '10px 12px', fontSize: 13 }}>
          <IconBolt size={14} stroke={1.5} style={{ color: 'var(--warning-text)', marginRight: 8, verticalAlign: 'middle' }} />
          {w.name || t('untitled')}
          {w.moduleName && (
            <span className="workflow-module-badge">{t(`module_${w.moduleName}`) || w.moduleName}</span>
          )}
          {w.moduleName && !w.createdBy && w.version === 1 && (
            <span style={{
              marginLeft: 6, padding: '1px 6px', borderRadius: 8, fontSize: 10, fontWeight: 600,
              background: 'var(--info-bg)', color: 'var(--info-text)', verticalAlign: 'middle',
            }}>{t('starter')}</span>
          )}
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
          {w.triggerType ? (triggerLabels[w.triggerType] || w.triggerType) : '\u2014'}
        </td>
        <td style={{ padding: '10px 12px', fontSize: 12, color: 'var(--text-light)' }}>
          {w.updatedAt ? new Date(w.updatedAt).toLocaleDateString() : '\u2014'}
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
  }

  return (
    <div style={{ padding: '16px 24px', maxWidth: 960 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
        <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0, display: 'flex', alignItems: 'center', gap: 8 }}>
          <IconBolt size={20} stroke={1.5} /> {t('workflows')}
        </h2>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          {/* Module filter dropdown */}
          <div style={{ position: 'relative', display: 'flex', alignItems: 'center' }}>
            <IconFilter size={14} stroke={1.5} style={{ color: 'var(--text-light)', marginRight: 4 }} />
            <select
              value={moduleFilter}
              onChange={e => setModuleFilter(e.target.value)}
              style={{
                fontSize: 12, padding: '5px 8px', borderRadius: 6,
                border: '1px solid var(--border)', background: 'var(--bg-input)',
                color: 'var(--text)', cursor: 'pointer',
              }}
            >
              <option value="">{t('all_modules')}</option>
              {availableModules.map(m => (
                <option key={m} value={m}>{t(`module_${m}`) || m}</option>
              ))}
            </select>
          </div>
          <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 16px', display: 'flex', alignItems: 'center', gap: 6 }} onClick={() => navigate('/workflows/new')}>
            <IconPlus size={14} stroke={2} /> {t('new_workflow')}
          </button>
        </div>
      </div>

      <p style={{ fontSize: 13, color: 'var(--text-light)', marginBottom: 16 }}>
        {loading ? t('loading') : `${filtered.length} workflow${filtered.length !== 1 ? 's' : ''}`}
      </p>

      {!loading && filtered.length === 0 ? (
        <div className="empty-state" style={{ padding: '48px 24px', textAlign: 'center' }}>
          <IconBolt size={40} stroke={1} style={{ color: 'var(--text-light)', marginBottom: 12, opacity: 0.5 }} />
          <h3 style={{ fontSize: 16, fontWeight: 500, margin: '0 0 8px', color: 'var(--text)' }}>
            {t('no_workflows')}
          </h3>
          <p style={{ fontSize: 13, color: 'var(--text-light)', margin: '0 0 20px', maxWidth: 400, marginLeft: 'auto', marginRight: 'auto' }}>
            {t('workflows_empty_hint')}
          </p>
          <button
            className="btn btn-primary"
            style={{ fontSize: 13, padding: '8px 20px', display: 'inline-flex', alignItems: 'center', gap: 6 }}
            onClick={() => navigate('/workflows/new')}
          >
            <IconPlus size={14} stroke={2} /> {t('create_first_workflow')}
          </button>
        </div>
      ) : (
        <div>
          {moduleGroups.map(group => {
            const moduleLabel = group.module === '_unassigned'
              ? t('other')
              : (t(`module_${group.module}`) || group.module)
            return (
              <div key={group.module} style={{ marginBottom: 16 }}>
                <div className="workflow-module-header">
                  <span className="workflow-module-label">{moduleLabel}</span>
                  <span className="workflow-module-count">({group.workflows.length})</span>
                </div>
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
                      {group.workflows.map(renderRow)}
                    </tbody>
                  </table>
                </div>
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}
