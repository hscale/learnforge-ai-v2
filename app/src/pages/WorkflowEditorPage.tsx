import { useCallback, useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { IconArrowLeft, IconDeviceFloppy, IconPlayerPlay, IconPlayerPause, IconRobot, IconHistory } from '@tabler/icons-react'
import WorkflowExecutionsPage from './WorkflowExecutionsPage'
import { useLocale } from '../hooks/useLocale'
import { useTheme } from '../hooks/useTheme'
import {
  BuilderCanvas,
  NodePalette,
  PropertyPanel,
  AIChatPanel,
  useBuilderStore,
  useChatStore,
  runAgent,
  buildAgentContext,
  serializeToJson,
  deserializeFromJson,
} from '@duradx/workflow-builder-react'
import { ReactFlowProvider } from '@xyflow/react'
import '@xyflow/react/dist/style.css'
import '@duradx/workflow-builder-react/styles.css'
import { registerBpmsNodes, loadAndRegisterNodeTypes } from '../workflow/bpms-nodes'
import { registerBpmsEditors } from '../workflow/bpms-editors'
import { STATUS_COLORS } from '../workflow/constants'
import * as workflowApi from '../workflow/api'

// Register BPMS nodes + editors once at module level
registerBpmsNodes()
registerBpmsEditors()

// Pre-configure AI — DuraDX defaults now point to aiproxies.win/gemini-2.5-flash
// Override via env: VITE_AI_API_KEY, VITE_AI_BASE_URL, VITE_AI_MODEL
if (import.meta.env.VITE_AI_API_KEY) {
  useChatStore.getState().setApiKey(import.meta.env.VITE_AI_API_KEY)
}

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
  const [showDesc, setShowDesc] = useState(false)
  const [showAI, setShowAI] = useState(false)
  const [activeTab, setActiveTab] = useState<'builder' | 'executions'>('builder')

  const store = useBuilderStore()

  // Load dynamic node types from API (module-contributed)
  useEffect(() => { loadAndRegisterNodeTypes() }, [])

  // Load existing workflow from backend
  useEffect(() => {
    if (!isNew && workflowId) {
      workflowApi.getWorkflow(workflowId)
        .then((wf) => {
          if (wf) {
            setName(wf.name || '')
            setDescription((wf.description as string) || '')
            setStatus(wf.status || 'draft')
            setDbId(wf.id)
            if (wf.description) setShowDesc(true)
            if (wf.definition) {
              try {
                // Handle both string (double-encoded) and object definitions
                let defObj = wf.definition as Record<string, unknown>
                if (typeof defObj === 'string') {
                  defObj = JSON.parse(defObj) as Record<string, unknown>
                }
                if (typeof defObj === 'object' && Object.keys(defObj).length > 0) {
                  // Check format: DuraDX "steps" format vs ReactFlow "nodes" format
                  if (Array.isArray(defObj.steps)) {
                    // DuraDX WorkflowDefinition format — use deserializer
                    const json = JSON.stringify(defObj)
                    const builderState = deserializeFromJson(json)
                    useBuilderStore.getState().loadState(builderState)
                  } else if (Array.isArray(defObj.nodes)) {
                    // Raw ReactFlow format (nodes + edges) — load directly into builder store
                    const rawNodes = defObj.nodes as Array<Record<string, unknown>>
                    const rawEdges = (defObj.edges || []) as Array<Record<string, unknown>>
                    const builderNodes = rawNodes.map((n: Record<string, unknown>) => ({
                      id: String(n.id || ''),
                      type: String(n.type || 'activity'),
                      label: String((n.data as Record<string, unknown>)?.label || n.type || ''),
                      description: '',
                      config: (n.data || {}) as Record<string, unknown>,
                      position: (n.position || { x: 0, y: 0 }) as { x: number; y: number },
                      metadata: {},
                    }))
                    const builderEdges = rawEdges.map((e: Record<string, unknown>) => ({
                      id: String(e.id || ''),
                      source: String(e.source || ''),
                      target: String(e.target || ''),
                      type: (e.type || 'default') as 'default' | 'conditional',
                      label: e.label as string | undefined,
                    }))
                    const store = useBuilderStore.getState()
                    store.loadState({
                      ...store,
                      nodes: builderNodes,
                      edges: builderEdges,
                      isDirty: false,
                    })
                  }
                }
              } catch (e) {
                console.error('Failed to deserialize workflow:', e)
              }
            }
          }
        })
        .catch((err) => console.error('Failed to load workflow:', err))
        .finally(() => setLoaded(true))
    } else {
      setLoaded(true)
    }
  }, [isNew, workflowId])

  const handleSave = useCallback(async () => {
    setSaving(true)
    try {
      const state = useBuilderStore.getState()
      const definition = JSON.parse(serializeToJson(state))

      if (dbId && !isNew) {
        await workflowApi.updateWorkflow(dbId, {
          name, description: description || null, definition, status,
        })
      } else {
        const result = await workflowApi.createWorkflow({
          name, description: description || undefined, definition,
        })
        if (result?.id) {
          setDbId(result.id)
          navigate(`/workflows/${result.id}`, { replace: true })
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
      await workflowApi.updateWorkflow(dbId, { status: newStatus })
      setStatus(newStatus)
    } catch (e) {
      console.error('Failed to update status:', e)
    }
  }, [dbId, status])

  if (!loaded) return <div className="page-loading">{t('loading')}</div>

  const statusStyle = STATUS_COLORS[status] || STATUS_COLORS.draft

  return (
    <ReactFlowProvider>
    <div className={theme === 'dark' ? 'dark' : ''} style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      {/* Top bar */}
      <div style={{
        display: 'flex', alignItems: 'center', gap: 8,
        padding: '8px 12px', borderBottom: '1px solid var(--border)',
        background: 'var(--bg-topbar)', flexShrink: 0,
      }}>
        <button className="btn btn-ghost" style={{ padding: '4px 8px', flexShrink: 0 }} onClick={() => navigate('/workflows')}>
          <IconArrowLeft size={16} stroke={1.5} />
        </button>

        {/* Name + optional description */}
        <div style={{ flex: 1, minWidth: 0 }}>
          <input
            value={name}
            onChange={e => setName(e.target.value)}
            placeholder={t('workflow_name_placeholder')}
            className="workflow-name-input"
            style={{
              border: '1px solid transparent', fontSize: 14, fontWeight: 500,
              outline: 'none', background: 'transparent', width: '100%',
              color: 'var(--text)', borderRadius: 6, padding: '2px 6px',
            }}
            onFocus={e => { e.target.style.borderColor = 'var(--border-focus, var(--accent))' }}
            onBlur={e => { e.target.style.borderColor = 'transparent' }}
          />
          {showDesc ? (
            <input
              value={description}
              onChange={e => setDescription(e.target.value)}
              placeholder={t('add_workflow_desc')}
              style={{
                border: 'none', fontSize: 11, color: 'var(--text-light)',
                outline: 'none', background: 'transparent', width: '100%',
                padding: '0 6px',
              }}
            />
          ) : (
            <button
              onClick={() => setShowDesc(true)}
              style={{
                border: 'none', background: 'none', cursor: 'pointer',
                fontSize: 11, color: 'var(--text-light)', padding: '0 6px',
              }}
            >
              {t('add_workflow_desc_btn')}
            </button>
          )}
        </div>

        {/* Status badge */}
        <span style={{
          padding: '3px 10px', borderRadius: 12, fontSize: 11, fontWeight: 600,
          background: statusStyle.bg, color: statusStyle.text, textTransform: 'uppercase',
          flexShrink: 0,
        }}>
          {status}
        </span>

        {/* Activate / Pause toggle */}
        {dbId && !isNew && (
          <button
            className="btn btn-ghost"
            style={{ padding: '4px 8px', display: 'flex', alignItems: 'center', gap: 4, fontSize: 12, flexShrink: 0 }}
            onClick={handleToggleStatus}
            title={status === 'active' ? t('pause_workflow') : t('activate_workflow')}
          >
            {status === 'active'
              ? <IconPlayerPause size={14} stroke={1.5} />
              : <IconPlayerPlay size={14} stroke={1.5} />}
            {status === 'active' ? t('pause_workflow') : t('activate_workflow')}
          </button>
        )}

        {/* Tab switcher: Builder / Executions */}
        {dbId && !isNew && (
          <div style={{ display: 'flex', borderRadius: 6, border: '1px solid var(--border)', overflow: 'hidden', flexShrink: 0 }}>
            <button
              className={`btn ${activeTab === 'builder' ? 'btn-primary' : 'btn-ghost'}`}
              style={{ padding: '4px 12px', fontSize: 12, borderRadius: 0 }}
              onClick={() => setActiveTab('builder')}
            >
              {t('properties_tab')}
            </button>
            <button
              className={`btn ${activeTab === 'executions' ? 'btn-primary' : 'btn-ghost'}`}
              style={{ padding: '4px 12px', fontSize: 12, borderRadius: 0, display: 'flex', alignItems: 'center', gap: 4 }}
              onClick={() => setActiveTab('executions')}
            >
              <IconHistory size={14} stroke={1.5} />
              {t('executions')}
            </button>
          </div>
        )}

        {/* AI Assistant toggle */}
        <button
          className={`btn ${showAI ? 'btn-primary' : 'btn-ghost'}`}
          style={{ padding: '4px 8px', display: 'flex', alignItems: 'center', gap: 4, fontSize: 12, flexShrink: 0 }}
          onClick={() => setShowAI(!showAI)}
          title={t('ai_assistant')}
        >
          <IconRobot size={14} stroke={1.5} />
          {t('ai_label')}
        </button>

        <button
          className="btn btn-primary"
          style={{ fontSize: 12, padding: '6px 16px', display: 'flex', alignItems: 'center', gap: 6, flexShrink: 0 }}
          onClick={handleSave}
          disabled={saving}
        >
          <IconDeviceFloppy size={14} stroke={1.5} />
          {saving ? t('saving') : t('save')}
        </button>
      </div>

      {/* Builder or Executions */}
      {activeTab === 'executions' && dbId ? (
        <div style={{ flex: 1, overflow: 'auto' }}>
          <WorkflowExecutionsPage workflowId={dbId} />
        </div>
      ) : (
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

          {/* Right panel: Property editor OR AI Chat */}
          {(store.selectedNodeId || showAI) && (
            <div style={{
              width: 360, borderLeft: '1px solid var(--border)',
              overflow: 'hidden', background: 'var(--bg-card)', flexShrink: 0,
              display: 'flex', flexDirection: 'column',
            }}>
              {/* Tab switcher when both are available */}
              {store.selectedNodeId && (
                <div style={{
                  display: 'flex', borderBottom: '1px solid var(--border)', flexShrink: 0,
                }}>
                  <button
                    onClick={() => setShowAI(false)}
                    style={{
                      flex: 1, padding: '8px 0', fontSize: 12, fontWeight: 500, cursor: 'pointer',
                      border: 'none', background: !showAI ? 'var(--bg-card)' : 'transparent',
                      color: !showAI ? 'var(--text)' : 'var(--text-light)',
                      borderBottom: !showAI ? '2px solid var(--accent)' : '2px solid transparent',
                    }}
                  >
                    {t('properties_tab')}
                  </button>
                  <button
                    onClick={() => setShowAI(true)}
                    style={{
                      flex: 1, padding: '8px 0', fontSize: 12, fontWeight: 500, cursor: 'pointer',
                      border: 'none', background: showAI ? 'var(--bg-card)' : 'transparent',
                      color: showAI ? 'var(--text)' : 'var(--text-light)',
                      borderBottom: showAI ? '2px solid var(--accent)' : '2px solid transparent',
                    }}
                  >
                    {t('ai_assistant')}
                  </button>
                </div>
              )}

              {/* Panel content */}
              <div style={{ flex: 1, overflow: 'auto' }}>
                {showAI ? <AIChatPanel /> : <PropertyPanel />}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
    </ReactFlowProvider>
  )
}
