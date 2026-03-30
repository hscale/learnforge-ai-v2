import { useCallback, useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { IconArrowLeft, IconDeviceFloppy } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'
import { useTheme } from '../hooks/useTheme'
import {
  BuilderCanvas,
  BuilderToolbar,
  NodePalette,
  PropertyPanel,
  useBuilderStore,
  serializeToJson,
  deserializeFromJson,
} from '@duradx/workflow-builder-react'
import { ReactFlowProvider } from '@xyflow/react'
import '@xyflow/react/dist/style.css'
import '@duradx/workflow-builder-react/styles.css'

export default function WorkflowEditorPage() {
  const { workflowId } = useParams<{ workflowId: string }>()
  const navigate = useNavigate()
  const { t } = useLocale()
  const { theme } = useTheme()
  const isNew = !workflowId || workflowId === 'new'

  const [name, setName] = useState(isNew ? 'New Workflow' : '')
  const [description, setDescription] = useState('')
  const [saving, setSaving] = useState(false)
  const [loaded, setLoaded] = useState(false)

  const store = useBuilderStore()

  // Load existing workflow from localStorage (simple persistence for now)
  useEffect(() => {
    if (!isNew && workflowId) {
      const saved = localStorage.getItem(`bpms_workflow_${workflowId}`)
      if (saved) {
        try {
          const data = JSON.parse(saved)
          setName(data.name || '')
          setDescription(data.description || '')
          deserializeFromJson(JSON.stringify(data.definition || {}))
        } catch (e) {
          console.error('Failed to load workflow:', e)
        }
      }
    }
    setLoaded(true)
  }, [isNew, workflowId])

  const handleSave = useCallback(() => {
    setSaving(true)
    try {
      const definition = JSON.parse(serializeToJson())
      const id = workflowId && workflowId !== 'new' ? workflowId : `wf_${Date.now()}`
      const data = { id, name, description, definition, updatedAt: new Date().toISOString() }

      // Save to localStorage
      localStorage.setItem(`bpms_workflow_${id}`, JSON.stringify(data))

      // Update workflow index
      const indexStr = localStorage.getItem('bpms_workflows') || '[]'
      const index: { id: string; name: string; updatedAt: string }[] = JSON.parse(indexStr)
      const existing = index.findIndex(w => w.id === id)
      const entry = { id, name, updatedAt: data.updatedAt }
      if (existing >= 0) index[existing] = entry
      else index.push(entry)
      localStorage.setItem('bpms_workflows', JSON.stringify(index))

      if (isNew) navigate(`/workflows/${id}`, { replace: true })
    } catch (e) {
      console.error('Failed to save:', e)
    }
    setSaving(false)
  }, [name, description, workflowId, isNew, navigate])

  if (!loaded) return <div className="page-loading">Loading...</div>

  return (
    <ReactFlowProvider>
    <div className={theme === 'dark' ? 'dark' : ''} style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      {/* Top bar */}
      <div style={{
        display: 'flex', alignItems: 'center', gap: 12,
        padding: '8px 16px', borderBottom: '1px solid var(--border)',
        background: 'var(--bg-topbar)', flexShrink: 0,
      }}>
        <button className="btn btn-ghost" style={{ padding: '4px 8px' }} onClick={() => navigate('/workflows')}>
          <IconArrowLeft size={16} stroke={1.5} />
        </button>

        <input
          value={name}
          onChange={e => setName(e.target.value)}
          placeholder="Workflow name"
          style={{
            border: 'none', fontSize: 15, fontWeight: 500,
            outline: 'none', background: 'transparent', flex: 1,
          }}
        />

        <BuilderToolbar />

        <button
          className="btn btn-primary"
          style={{ fontSize: 12, padding: '6px 16px', display: 'flex', alignItems: 'center', gap: 6 }}
          onClick={handleSave}
          disabled={saving}
        >
          <IconDeviceFloppy size={14} stroke={1.5} />
          {saving ? t('saving') : t('save')}
        </button>
      </div>

      {/* Builder */}
      <div style={{ display: 'flex', flex: 1, minHeight: 0 }}>
        {/* Node palette (left) */}
        <div style={{
          width: 240, borderRight: '1px solid var(--border)',
          overflow: 'auto', background: 'var(--bg-sidebar)', flexShrink: 0,
        }}>
          <NodePalette />
        </div>

        {/* Canvas (center) */}
        <div style={{ flex: 1, position: 'relative' }}>
          <BuilderCanvas />
        </div>

        {/* Property panel (right) */}
        {store.selectedNodeId && (
          <div style={{
            width: 320, borderLeft: '1px solid var(--border)',
            overflow: 'auto', background: 'var(--bg-card)', flexShrink: 0,
          }}>
            <PropertyPanel />
          </div>
        )}
      </div>
    </div>
    </ReactFlowProvider>
  )
}
