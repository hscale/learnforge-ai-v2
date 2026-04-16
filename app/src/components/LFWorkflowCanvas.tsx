import { useMemo, useCallback } from 'react'
import {
  ReactFlow,
  ReactFlowProvider,
  Background,
  type Node,
  type Edge,
  type NodeProps,
  Handle,
  Position,
} from '@xyflow/react'
import '@xyflow/react/dist/style.css'

// ─── Types (matching backend WorkflowExecution) ────────────────

interface WorkflowNode {
  id: string
  type: string
  label: string
  status: string
  duration?: string
  action_required?: boolean
  action_options?: string[]
  result?: string
  position: { x: number; y: number }
}

interface WorkflowEdge {
  id: string
  source: string
  target: string
  label?: string
}

interface WorkflowExecution {
  workflow_name: string
  status: string
  nodes: WorkflowNode[]
  edges: WorkflowEdge[]
  current_node: string
}

interface LFWorkflowCanvasProps {
  workflow: WorkflowExecution
}

// ─── Status Colors ─────────────────────────────────────────────

const STATUS_COLORS: Record<string, { border: string; bg: string; text: string; accent: string }> = {
  pending:   { border: '#d1d5db', bg: 'var(--bg-card, #fff)',     text: 'var(--text-light, #9ca3af)', accent: '#9ca3af' },
  running:   { border: '#3b82f6', bg: 'var(--bg-card, #fff)',     text: 'var(--text, #1f2937)',       accent: '#3b82f6' },
  completed: { border: '#22c55e', bg: 'var(--bg-card, #fff)',     text: 'var(--text, #1f2937)',       accent: '#22c55e' },
  failed:    { border: '#ef4444', bg: 'var(--bg-card, #fff)',     text: 'var(--text, #1f2937)',       accent: '#ef4444' },
  waiting:   { border: '#f59e0b', bg: 'var(--bg-card, #fff)',     text: 'var(--text, #1f2937)',       accent: '#f59e0b' },
  skipped:   { border: '#d1d5db', bg: 'var(--bg-card, #f9fafb)', text: 'var(--text-light, #9ca3af)', accent: '#9ca3af' },
}

// ─── Node Type Icons (SVG paths) ───────────────────────────────

const TYPE_ICONS: Record<string, string> = {
  'trigger':      'M13 10V3L4 14h7v7l9-11h-7z',
  'ai.vision':    'M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6z',
  'ai.generate':  'M12 2L2 7l10 5 10-5-10-5z M2 17l10 5 10-5 M2 12l10 5 10-5',
  'ai.image':     'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z M8.5 10a1.5 1.5 0 1 0 0-3 1.5 1.5 0 0 0 0 3z M21 15l-5-5L5 21',
  'ai.tts':       'M11 5L6 9H2v6h4l5 4V5z M15.54 8.46a5 5 0 0 1 0 7.07 M19.07 4.93a10 10 0 0 1 0 14.14',
  'human.review': 'M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2 M8.5 3a4 4 0 1 0 0 8 4 4 0 0 0 0-8z M20 8v6 M23 11h-6',
  'parallel':     'M16 3h5v5 M4 20L21 3 M21 16v5h-5 M15 15l6 6 M4 4l5 5',
  'done':         'M22 11.08V12a10 10 0 1 1-5.93-9.14 M22 4L12 14.01l-3-3',
}

// ─── Status Labels ─────────────────────────────────────────────

const STATUS_LABELS: Record<string, string> = {
  pending: '',
  running: 'Dang xu ly...',
  completed: 'Hoan thanh',
  failed: 'That bai',
  waiting: 'Cho duyet',
  skipped: 'Bo qua',
}

// ─── Custom Node Component ─────────────────────────────────────

function PipelineNode({ data }: NodeProps) {
  const status = (data.status as string) || 'pending'
  const colors = STATUS_COLORS[status] || STATUS_COLORS.pending
  const icon = TYPE_ICONS[(data.nodeType as string)] || TYPE_ICONS['ai.generate']
  const isActive = status === 'running' || status === 'waiting'

  return (
    <div
      className={`lf-pipeline-node ${isActive ? 'lf-node-active' : ''} ${status === 'waiting' ? 'lf-node-waiting' : ''}`}
      style={{
        background: colors.bg,
        border: `2px solid ${colors.border}`,
        borderRadius: 10,
        padding: 0,
        minWidth: 180,
        maxWidth: 220,
        overflow: 'hidden',
        position: 'relative',
      }}
    >
      {/* Accent bar */}
      <div style={{
        height: 4,
        background: colors.accent,
        borderRadius: '8px 8px 0 0',
      }} />

      <div style={{ padding: '8px 12px 10px', display: 'flex', alignItems: 'flex-start', gap: 8 }}>
        {/* Icon */}
        <svg
          width={18} height={18} viewBox="0 0 24 24"
          fill="none" stroke={colors.accent} strokeWidth="2"
          strokeLinecap="round" strokeLinejoin="round"
          style={{ flexShrink: 0, marginTop: 1 }}
        >
          <path d={icon} />
        </svg>

        <div style={{ flex: 1, minWidth: 0 }}>
          {/* Label */}
          <div style={{
            fontSize: 12,
            fontWeight: 600,
            color: colors.text,
            lineHeight: 1.3,
            marginBottom: 2,
          }}>
            {data.label as string}
          </div>

          {/* Status + duration row */}
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 10 }}>
            {status !== 'pending' && (
              <span style={{
                display: 'inline-flex',
                alignItems: 'center',
                gap: 3,
                padding: '1px 6px',
                borderRadius: 4,
                background: `${colors.accent}18`,
                color: colors.accent,
                fontWeight: 600,
                fontSize: 9,
                textTransform: 'uppercase',
                letterSpacing: '0.03em',
              }}>
                <span style={{
                  width: 5, height: 5, borderRadius: '50%',
                  background: colors.accent,
                  display: 'inline-block',
                }} />
                {STATUS_LABELS[status]}
              </span>
            )}
            {data.duration && status === 'completed' && (
              <span style={{ color: 'var(--text-light, #9ca3af)', fontSize: 10 }}>
                {data.duration as string}
              </span>
            )}
          </div>

          {/* Result message */}
          {data.result && (
            <div style={{
              fontSize: 10,
              color: 'var(--text-light, #6b7280)',
              marginTop: 3,
              whiteSpace: 'nowrap',
              overflow: 'hidden',
              textOverflow: 'ellipsis',
            }}>
              {data.result as string}
            </div>
          )}
        </div>
      </div>

      {/* Handles */}
      <Handle type="target" position={Position.Top} style={{ background: colors.accent, width: 6, height: 6, border: 'none' }} />
      <Handle type="source" position={Position.Bottom} style={{ background: colors.accent, width: 6, height: 6, border: 'none' }} />
    </div>
  )
}

const nodeTypes = { pipeline: PipelineNode }

// ─── Main Component ────────────────────────────────────────────

function LFWorkflowCanvasInner({ workflow }: LFWorkflowCanvasProps) {
  // Convert backend nodes to ReactFlow nodes
  const rfNodes: Node[] = useMemo(() => {
    if (!workflow?.nodes) return []
    return workflow.nodes.map((n) => ({
      id: n.id,
      type: 'pipeline',
      position: { x: n.position.x - 90, y: n.position.y },
      data: {
        label: n.label,
        status: n.status,
        nodeType: n.type,
        duration: n.duration,
        result: n.result,
        actionRequired: n.action_required,
      },
      draggable: false,
      selectable: false,
      connectable: false,
    }))
  }, [workflow?.nodes])

  // Convert backend edges to ReactFlow edges
  const rfEdges: Edge[] = useMemo(() => {
    if (!workflow?.edges) return []
    // Build a status lookup
    const statusMap: Record<string, string> = {}
    workflow.nodes?.forEach((n) => { statusMap[n.id] = n.status })

    return workflow.edges.map((e) => {
      const sourceStatus = statusMap[e.source] || 'pending'
      const isCompleted = sourceStatus === 'completed'
      return {
        id: e.id,
        source: e.source,
        target: e.target,
        label: e.label,
        animated: isCompleted,
        style: {
          stroke: isCompleted ? '#22c55e' : 'var(--border, #d1d5db)',
          strokeWidth: isCompleted ? 2 : 1.5,
        },
        labelStyle: {
          fontSize: 10,
          fill: 'var(--text-light, #6b7280)',
        },
      }
    })
  }, [workflow?.edges, workflow?.nodes])

  const onInit = useCallback((instance: any) => {
    setTimeout(() => instance.fitView({ padding: 0.15 }), 50)
  }, [])

  if (!workflow?.nodes?.length) return null

  return (
    <div className="lf-workflow-canvas" style={{
      width: '100%',
      height: 520,
      borderRadius: 12,
      border: '1px solid var(--border, #e5e7eb)',
      background: 'var(--bg, #fff)',
      overflow: 'hidden',
      marginBottom: 24,
    }}>
      <ReactFlow
        nodes={rfNodes}
        edges={rfEdges}
        nodeTypes={nodeTypes}
        onInit={onInit}
        fitView
        fitViewOptions={{ padding: 0.15 }}
        nodesDraggable={false}
        nodesConnectable={false}
        elementsSelectable={false}
        panOnDrag
        zoomOnScroll
        zoomOnPinch
        minZoom={0.3}
        maxZoom={1.5}
        proOptions={{ hideAttribution: true }}
      >
        <Background color="var(--border, #e5e7eb)" gap={20} size={1} />
      </ReactFlow>
    </div>
  )
}

export default function LFWorkflowCanvas(props: LFWorkflowCanvasProps) {
  return (
    <ReactFlowProvider>
      <LFWorkflowCanvasInner {...props} />
    </ReactFlowProvider>
  )
}
