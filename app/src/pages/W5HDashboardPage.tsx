import { useEffect, useState, useCallback } from 'react'
import { getValidToken } from '../graphql/client'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9093'

// ─── Types ──────────────────────────────────────────────────

interface ServiceInfo {
  name: string
  status: string
  detail?: string
  endpoint?: string
}

interface IntegrationData {
  who: { user: string; email: string; role: string; workspace: string }
  what: { activeJobs: number; completedCourses: number; pendingReviews: number }
  when: Array<{ event: string; timestamp: string; type: string }>
  where: { services: ServiceInfo[] }
  why: { coursesGenerated: number; avgGenerationTimeSec: number; approvalRate: number; totalReviews: number }
  how: Record<string, string>
}

// ─── Service Architecture SVG ───────────────────────────────

function ArchitectureDiagram({ services }: { services: ServiceInfo[] }) {
  const statusColor = (name: string) => {
    const svc = services.find(s => s.name.includes(name))
    if (!svc) return '#9ca3af'
    return svc.status === 'up' || svc.status === 'configured' ? '#22c55e' : svc.status === 'down' ? '#ef4444' : '#f59e0b'
  }

  const statusLabel = (name: string) => {
    const svc = services.find(s => s.name.includes(name))
    return svc?.detail || svc?.status || ''
  }

  // Service box positions
  const nodes = [
    { id: 'frontend', label: 'React Frontend', sub: 'Vite + Apollo', x: 80, y: 80, w: 150 },
    { id: 'api', label: 'Go API', sub: 'Chi v5 + pgx v5', x: 330, y: 80, w: 140 },
    { id: 'qwen', label: 'Qwen AI', sub: statusLabel('Qwen'), x: 580, y: 10, w: 140 },
    { id: 'chatbot', label: 'AI Chatbot', sub: statusLabel('Chatbot'), x: 580, y: 80, w: 140 },
    { id: 'memorix', label: 'Memorix Memory', sub: statusLabel('Memorix'), x: 580, y: 150, w: 155 },
    { id: 'postgres', label: 'PostgreSQL', sub: statusLabel('PostgreSQL'), x: 580, y: 220, w: 140 },
    { id: 'duradx', label: 'DuraDX Workflows', sub: statusLabel('DuraDX'), x: 330, y: 230, w: 160 },
    { id: 'tasks', label: 'Task Engine', sub: statusLabel('Task'), x: 80, y: 230, w: 150 },
  ]

  const edges = [
    { from: 'frontend', to: 'api' },
    { from: 'api', to: 'qwen' },
    { from: 'api', to: 'chatbot' },
    { from: 'api', to: 'memorix' },
    { from: 'api', to: 'postgres' },
    { from: 'api', to: 'duradx' },
    { from: 'duradx', to: 'tasks' },
    { from: 'frontend', to: 'tasks' },
  ]

  const nodeMap: Record<string, typeof nodes[0]> = {}
  nodes.forEach(n => { nodeMap[n.id] = n })

  return (
    <svg viewBox="0 0 780 310" style={{ width: '100%', height: 'auto', minHeight: 220 }}>
      {/* Connection lines */}
      {edges.map((e, i) => {
        const from = nodeMap[e.from]
        const to = nodeMap[e.to]
        const x1 = from.x + from.w / 2
        const y1 = from.y + 22
        const x2 = to.x + to.w / 2
        const y2 = to.y + 22
        return (
          <line key={i} x1={x1} y1={y1} x2={x2} y2={y2}
            stroke="var(--border, #d1d5db)" strokeWidth="1.5"
            strokeDasharray="6 3" className="w5h-connection-line" />
        )
      })}

      {/* Service nodes */}
      {nodes.map(node => {
        const color = node.id === 'frontend' ? '#3b82f6' :
                      node.id === 'api' ? '#8b5cf6' :
                      statusColor(node.label.split(' ')[0])
        return (
          <g key={node.id}>
            <rect x={node.x} y={node.y} width={node.w} height={44}
              rx={8} fill="var(--bg-card, #fff)"
              stroke={color} strokeWidth="1.5" />
            {/* Status dot */}
            <circle cx={node.x + 14} cy={node.y + 15} r={4}
              fill={color} className="w5h-status-dot" />
            {/* Label */}
            <text x={node.x + 24} y={node.y + 18}
              fontSize="11" fontWeight="600" fill="var(--text, #1f2937)"
              fontFamily="system-ui, sans-serif">
              {node.label}
            </text>
            {/* Sub label */}
            <text x={node.x + 24} y={node.y + 34}
              fontSize="9" fill="var(--text-light, #6b7280)"
              fontFamily="system-ui, sans-serif">
              {node.sub}
            </text>
          </g>
        )
      })}
    </svg>
  )
}

// ─── Panel Component ────────────────────────────────────────

function Panel({ title, children, span }: { title: string; children: React.ReactNode; span?: number }) {
  return (
    <div className="w5h-panel" style={{ gridColumn: span ? `span ${span}` : undefined }}>
      <div className="w5h-panel-header">
        <span className="w5h-badge">{title}</span>
      </div>
      <div className="w5h-panel-body">
        {children}
      </div>
    </div>
  )
}

// ─── Metric Card ────────────────────────────────────────────

function Metric({ label, value, unit }: { label: string; value: number | string; unit?: string }) {
  return (
    <div style={{ textAlign: 'center' }}>
      <div style={{ fontSize: 28, fontWeight: 700, color: 'var(--primary, #4f46e5)', lineHeight: 1.2 }}>
        {value}{unit && <span style={{ fontSize: 14, fontWeight: 400, color: 'var(--text-light)' }}>{unit}</span>}
      </div>
      <div style={{ fontSize: 11, color: 'var(--text-light, #6b7280)', marginTop: 2 }}>{label}</div>
    </div>
  )
}

// ─── Main Component ─────────────────────────────────────────

export default function W5HDashboardPage() {
  const [data, setData] = useState<IntegrationData | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const fetchStatus = useCallback(async () => {
    try {
      const token = await getValidToken()
      const res = await fetch(`${API_URL}/learnforge/integration/status`, {
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const json = await res.json()
      setData(json)
      setError('')
    } catch (e: any) {
      setError(e.message || 'Failed to load')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchStatus()
    const interval = setInterval(fetchStatus, 5000)
    return () => clearInterval(interval)
  }, [fetchStatus])

  if (loading && !data) {
    return <div style={{ padding: 40, textAlign: 'center', color: 'var(--text-light)' }}>Loading integration status...</div>
  }

  if (error && !data) {
    return <div style={{ padding: 40, textAlign: 'center', color: '#ef4444' }}>Error: {error}</div>
  }

  if (!data) return null

  const services = data.where?.services || []
  const events = data.when || []
  const howEntries = data.how ? Object.entries(data.how) : []

  return (
    <div style={{ padding: '1.5rem', maxWidth: 1200, margin: '0 auto' }}>
      {/* Header */}
      <div style={{ marginBottom: '1.5rem' }}>
        <h1 style={{ fontSize: '1.5rem', fontWeight: 700, color: 'var(--text)', margin: 0 }}>
          Integration Hub
        </h1>
        <p style={{ color: 'var(--text-light)', marginTop: '0.35rem', fontSize: '0.85rem' }}>
          W5H System Architecture &mdash; LearnForge AI Platform
        </p>
      </div>

      {/* Grid */}
      <div className="w5h-grid">
        {/* WHO */}
        <Panel title="WHO">
          <div style={{ fontSize: 15, fontWeight: 600, color: 'var(--text)', marginBottom: 4 }}>
            {data.who.user || data.who.email}
          </div>
          <div style={{ fontSize: 12, color: 'var(--text-light)', marginBottom: 8 }}>
            {data.who.email}
          </div>
          <div style={{ display: 'flex', gap: 8 }}>
            <span className="w5h-tag">{data.who.role}</span>
            <span className="w5h-tag">{data.who.workspace}</span>
          </div>
        </Panel>

        {/* WHAT */}
        <Panel title="WHAT">
          <div style={{ display: 'flex', gap: 20, justifyContent: 'center', padding: '8px 0' }}>
            <Metric label="Active Jobs" value={data.what.activeJobs} />
            <Metric label="Courses" value={data.what.completedCourses} />
            <Metric label="Pending Reviews" value={data.what.pendingReviews} />
          </div>
        </Panel>

        {/* WHEN */}
        <Panel title="WHEN">
          {events.length === 0 ? (
            <div style={{ fontSize: 12, color: 'var(--text-light)', padding: '8px 0' }}>No recent events</div>
          ) : (
            <div style={{ maxHeight: 150, overflowY: 'auto' }}>
              {events.slice(0, 6).map((e, i) => (
                <div key={i} style={{
                  display: 'flex', justifyContent: 'space-between', alignItems: 'center',
                  padding: '4px 0', borderBottom: i < events.length - 1 ? '1px solid var(--border, #e5e7eb)' : 'none',
                }}>
                  <span style={{ fontSize: 11, color: 'var(--text)', flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {e.event}
                  </span>
                  <span style={{ fontSize: 10, color: 'var(--text-light)', flexShrink: 0, marginLeft: 8 }}>
                    {new Date(e.timestamp).toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit' })}
                  </span>
                </div>
              ))}
            </div>
          )}
        </Panel>

        {/* WHERE — Architecture Diagram (full width) */}
        <Panel title="WHERE" span={3}>
          <ArchitectureDiagram services={services} />
          <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap', marginTop: 8 }}>
            {services.map((s, i) => (
              <div key={i} style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 11 }}>
                <span style={{
                  width: 8, height: 8, borderRadius: '50%',
                  background: s.status === 'up' || s.status === 'configured' ? '#22c55e' : s.status === 'down' ? '#ef4444' : '#f59e0b',
                  display: 'inline-block',
                }} />
                <span style={{ color: 'var(--text)', fontWeight: 500 }}>{s.name}</span>
                <span style={{ color: 'var(--text-light)' }}>
                  {s.status === 'up' || s.status === 'configured' ? s.detail || s.status : s.status}
                </span>
              </div>
            ))}
          </div>
        </Panel>

        {/* WHY */}
        <Panel title="WHY">
          <div style={{ display: 'flex', gap: 20, justifyContent: 'center', padding: '8px 0', flexWrap: 'wrap' }}>
            <Metric label="Courses Generated" value={data.why.coursesGenerated} />
            <Metric label="Avg Generation" value={data.why.avgGenerationTimeSec > 0 ? Math.round(data.why.avgGenerationTimeSec / 60) : 0} unit="m" />
            <Metric label="Approval Rate" value={data.why.totalReviews > 0 ? `${Math.round(data.why.approvalRate * 100)}` : 'N/A'} unit={data.why.totalReviews > 0 ? '%' : ''} />
          </div>
        </Panel>

        {/* HOW */}
        <Panel title="HOW" span={2}>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', padding: '4px 0' }}>
            {howEntries.map(([key, value]) => (
              <div key={key} className="w5h-tech-badge">
                <span style={{ fontSize: 9, color: 'var(--text-light)', textTransform: 'uppercase', letterSpacing: '0.04em' }}>{key}</span>
                <span style={{ fontSize: 12, fontWeight: 600, color: 'var(--text)' }}>{value}</span>
              </div>
            ))}
          </div>
        </Panel>
      </div>
    </div>
  )
}
