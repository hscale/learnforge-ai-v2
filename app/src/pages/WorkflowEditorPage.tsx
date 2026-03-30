import { useCallback, useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { IconArrowLeft, IconDeviceFloppy, IconPlayerPlay, IconPlayerPause } from '@tabler/icons-react'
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
import { metaClient } from '../graphql/client'
import { registerBpmsNodes, loadAndRegisterNodeTypes } from '../workflow/bpms-nodes'
import { registerBpmsEditors } from '../workflow/bpms-editors'
import { STATUS_COLORS, GET_WORKFLOW, CREATE_WORKFLOW, UPDATE_WORKFLOW } from '../workflow/constants'

// Register BPMS nodes + editors once at module level
registerBpmsNodes()
registerBpmsEditors()

export default function WorkflowEditorPage() {
  const { workflowId } = useParams<{ workflowId: string }>()
  const navigate = useNavigate()
  const { t } = useLocale()
  const { theme } = useTheme()
  const isNew = !workflowId || workflowId === 'new'

  const [name, setName] = useState(isNew ? 'New Workflow' : '')
  const [description, setDescription] = useState('')
  const [status, setStatus] = useState('draft')
  const [dbId, setDbId] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [loaded, setLoaded] = useState(false)

  const store = useBuilderStore()

  // Load dynamic node types from API (module-contributed)
  useEffect(() => { loadAndRegisterNodeTypes() }, [])

  // Load existing workflow from backend
  useEffect(() => {
    if (!isNew && workflowId) {
      metaClient
        .query({ query: GET_WORKFLOW, variables: { id: workflowId }, fetchPolicy: 'network-only' })
        .then(({ data }) => {
          const wf = data?.workflow
          if (wf) {
            setName(wf.name || '')
            setDescription(wf.description || '')
            setStatus(wf.status || 'draft')
            setDbId(wf.id)
            if (wf.definition && Object.keys(wf.definition).length > 0) {
              try {
                deserializeFromJson(typeof wf.definition === 'string' ? wf.definition : JSON.stringify(wf.definition))
              } catch (e) {
                console.error('Failed to deserialize workflow:', e)
              }
            }
          }
        })
        .catch((err) => {
          console.error('Failed to load workflow:', err)
          // Fallback: try localStorage for backward compat
          const saved = localStorage.getItem(`bpms_workflow_${workflowId}`)
          if (saved) {
            try {
              const data = JSON.parse(saved)
              setName(data.name || '')
              setDescription(data.description || '')
              if (data.definition) deserializeFromJson(JSON.stringify(data.definition))
            } catch { /* ignore */ }
          }
        })
        .finally(() => setLoaded(true))
    } else {
      setLoaded(true)
    }
  }, [isNew, workflowId])

  const handleSave = useCallback(async () => {
    setSaving(true)
    try {
      const definition = JSON.parse(serializeToJson())

      if (dbId && !isNew) {
        // Update existing
        await metaClient.mutate({
          mutation: UPDATE_WORKFLOW,
          variables: {
            id: dbId,
            input: { name, description: description || null, definition, status },
          },
        })
      } else {
        // Create new
        const { data } = await metaClient.mutate({
          mutation: CREATE_WORKFLOW,
          variables: {
            input: { name, description: description || null, definition },
          },
        })
        const newId = data?.createWorkflow?.id
        if (newId) {
          setDbId(newId)
          navigate(`/workflows/${newId}`, { replace: true })
        }
      }
    } catch (e) {
      console.error('Failed to save:', e)
    }
    setSaving(false)
  }, [name, description, status, dbId, isNew, navigate])

  const handleToggleStatus = useCallback(async () => {
    if (!dbId) return
    const newStatus = status === 'active' ? 'paused' : 'active'
    try {
      await metaClient.mutate({
        mutation: UPDATE_WORKFLOW,
        variables: { id: dbId, input: { status: newStatus } },
      })
      setStatus(newStatus)
    } catch (e) {
      console.error('Failed to update status:', e)
    }
  }, [dbId, status])

  if (!loaded) return <div className="page-loading">Loading...</div>

  const statusStyle = STATUS_COLORS[status] || STATUS_COLORS.draft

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
            color: 'var(--text)',
          }}
        />

        {/* Status badge */}
        <span style={{
          padding: '3px 10px', borderRadius: 12, fontSize: 11, fontWeight: 600,
          background: statusStyle.bg, color: statusStyle.text, textTransform: 'uppercase',
        }}>
          {status}
        </span>

        {/* Activate / Pause toggle */}
        {dbId && !isNew && (
          <button
            className="btn btn-ghost"
            style={{ padding: '4px 8px', display: 'flex', alignItems: 'center', gap: 4, fontSize: 12 }}
            onClick={handleToggleStatus}
            title={status === 'active' ? 'Pause workflow' : 'Activate workflow'}
          >
            {status === 'active'
              ? <IconPlayerPause size={14} stroke={1.5} />
              : <IconPlayerPlay size={14} stroke={1.5} />}
            {status === 'active' ? 'Pause' : 'Activate'}
          </button>
        )}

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
