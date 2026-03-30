import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { IconBolt, IconPlus, IconTrash } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

interface WorkflowEntry {
  id: string
  name: string
  updatedAt: string
}

export default function WorkflowListPage() {
  const navigate = useNavigate()
  const { t } = useLocale()
  const [workflows, setWorkflows] = useState<WorkflowEntry[]>([])

  useEffect(() => {
    const indexStr = localStorage.getItem('bpms_workflows') || '[]'
    try {
      setWorkflows(JSON.parse(indexStr))
    } catch { setWorkflows([]) }
  }, [])

  const handleDelete = (id: string) => {
    if (!confirm('Delete this workflow?')) return
    localStorage.removeItem(`bpms_workflow_${id}`)
    const updated = workflows.filter(w => w.id !== id)
    localStorage.setItem('bpms_workflows', JSON.stringify(updated))
    setWorkflows(updated)
  }

  return (
    <div style={{ padding: '16px 24px', maxWidth: 900 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
        <h2 style={{ fontSize: 20, fontWeight: 500, margin: 0, display: 'flex', alignItems: 'center', gap: 8 }}>
          <IconBolt size={20} stroke={1.5} /> {t('workflows')}
        </h2>
        <button className="btn btn-primary" style={{ fontSize: 12, padding: '6px 16px', display: 'flex', alignItems: 'center', gap: 6 }} onClick={() => navigate('/workflows/new')}>
          <IconPlus size={14} stroke={2} /> {t('new_workflow')}
        </button>
      </div>

      <p style={{ fontSize: 13, color: 'var(--text-light)', marginBottom: 16 }}>
        {workflows.length} workflow{workflows.length !== 1 ? 's' : ''}
      </p>

      {workflows.length === 0 ? (
        <div className="empty-state">No workflows yet. Click "New Workflow" to create your first automation.</div>
      ) : (
        <div style={{ border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr style={{ background: 'var(--bg-sidebar)', borderBottom: '1px solid var(--border)' }}>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>Name</th>
                <th style={{ textAlign: 'left', padding: '8px 12px', fontSize: 12, fontWeight: 500, color: 'var(--text-light)' }}>Last Updated</th>
                <th style={{ width: 60 }}></th>
              </tr>
            </thead>
            <tbody>
              {workflows.map(w => (
                <tr key={w.id} style={{ borderBottom: '1px solid var(--border)', cursor: 'pointer' }} className="clickable-row" onClick={() => navigate(`/workflows/${w.id}`)}>
                  <td style={{ padding: '10px 12px', fontSize: 13 }}>
                    <IconBolt size={14} stroke={1.5} style={{ color: '#f59e0b', marginRight: 8, verticalAlign: 'middle' }} />
                    {w.name || 'Untitled'}
                  </td>
                  <td style={{ padding: '10px 12px', fontSize: 12, color: 'var(--text-light)' }}>
                    {w.updatedAt ? new Date(w.updatedAt).toLocaleString() : '—'}
                  </td>
                  <td style={{ padding: '10px 12px' }}>
                    <button className="btn btn-ghost" style={{ padding: 4 }} onClick={e => { e.stopPropagation(); handleDelete(w.id) }}>
                      <IconTrash size={14} stroke={1.5} style={{ color: 'var(--border)' }} />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
