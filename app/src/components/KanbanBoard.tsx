import { useNavigate } from 'react-router-dom'
import { useLocale } from '../hooks/useLocale'

interface Props {
  records: Record<string, unknown>[]
  stageField: string
  singular: string
}

const STAGE_COLORS: Record<string, string> = {
  'NEW': '#6366f1',
  'OPEN': '#3b82f6',
  'IN_PROGRESS': '#f59e0b',
  'WON': '#10b981',
  'LOST': '#ef4444',
  'CLOSED': '#6b7280',
  'QUALIFIED': '#8b5cf6',
  'PROPOSAL': '#f97316',
  'NEGOTIATION': '#ec4899',
}

function getStageColor(stage: string): string {
  const upper = stage.toUpperCase().replace(/\s+/g, '_')
  return STAGE_COLORS[upper] || '#6b7280'
}

function getDisplayName(rec: Record<string, unknown>): string {
  return String(
    rec.name || rec.name_first_name || rec.title || rec.subject || rec.id || 'Untitled'
  )
}

function getAmount(rec: Record<string, unknown>): string | null {
  if (rec.amount !== null && rec.amount !== undefined) {
    const num = Number(rec.amount)
    return isNaN(num) ? null : `$${num.toLocaleString()}`
  }
  return null
}

function getCloseDate(rec: Record<string, unknown>): string | null {
  const val = rec.close_date || rec.closeDate || rec.close_date_date
  if (!val) return null
  const d = new Date(String(val))
  if (isNaN(d.getTime())) return null
  return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

function getCompany(rec: Record<string, unknown>): string | null {
  const val = rec.company_id || rec.companyId || rec.company_name
  if (!val) return null
  const s = String(val)
  return s.length > 12 ? s.slice(0, 12) + '\u2026' : s
}

export default function KanbanBoard({ records, stageField, singular }: Props) {
  const { t } = useLocale()
  const navigate = useNavigate()

  // Group records by stage
  const stages = new Map<string, Record<string, unknown>[]>()
  for (const rec of records) {
    const stage = String(rec[stageField] || t('no_stage'))
    if (!stages.has(stage)) stages.set(stage, [])
    stages.get(stage)!.push(rec)
  }

  // Sort stages alphabetically but keep "No Stage" last
  const stageNames = [...stages.keys()].sort((a, b) => {
    if (a === t('no_stage')) return 1
    if (b === t('no_stage')) return -1
    return a.localeCompare(b)
  })

  return (
    <div className="kanban-board">
      {stageNames.map(stage => {
        const items = stages.get(stage) || []
        const color = getStageColor(stage)
        // Compute total amount for the column
        let totalAmount = 0
        for (const rec of items) {
          if (rec.amount !== null && rec.amount !== undefined) {
            const num = Number(rec.amount)
            if (!isNaN(num)) totalAmount += num
          }
        }
        return (
          <div key={stage} className="kanban-column">
            <div className="kanban-column-header">
              <span className="kanban-stage-dot" style={{ background: color }} />
              <span className="kanban-stage-name">{stage}</span>
              <span className="kanban-stage-count">{items.length}</span>
              {totalAmount > 0 && (
                <span style={{ fontSize: 11, color: 'var(--text-light)', marginLeft: 4 }}>
                  ${totalAmount.toLocaleString()}
                </span>
              )}
            </div>
            <div className="kanban-cards">
              {items.map(rec => {
                const amount = getAmount(rec)
                const closeDate = getCloseDate(rec)
                const company = getCompany(rec)
                return (
                  <div
                    key={rec.id as string}
                    className="kanban-card"
                    onClick={() => navigate(`/object/${singular}/${rec.id}`)}
                  >
                    <div className="kanban-card-title">{getDisplayName(rec)}</div>
                    {(amount || closeDate || company) && (
                      <div className="kanban-card-details">
                        {amount && <span className="kanban-card-amount">{amount}</span>}
                        {closeDate && <span className="kanban-card-date">{closeDate}</span>}
                        {company && <span className="kanban-card-company">{company}</span>}
                      </div>
                    )}
                  </div>
                )
              })}
              {items.length === 0 && (
                <div className="kanban-empty">{t('no_items')}</div>
              )}
            </div>
          </div>
        )
      })}
    </div>
  )
}
