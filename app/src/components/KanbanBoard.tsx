import { useState, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import { useLocale } from '../hooks/useLocale'
import { DndContext, DragOverlay, closestCenter, useDroppable, useDraggable, PointerSensor, useSensor, useSensors } from '@dnd-kit/core'
import type { DragStartEvent, DragEndEvent } from '@dnd-kit/core'

interface Props {
  records: Record<string, unknown>[]
  stageField: string
  singular: string
  onStageChange?: (recordId: string, newStage: string, oldStage: string) => void
  onUndo?: () => void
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

function DraggableCard({ id, children }: { id: string, children: React.ReactNode }) {
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({ id })
  const style = transform ? { transform: `translate(${transform.x}px, ${transform.y}px)`, opacity: isDragging ? 0.5 : 1 } : undefined
  return (
    <div ref={setNodeRef} style={style} {...listeners} {...attributes}>
      {children}
    </div>
  )
}

function DroppableColumn({ id, children }: { id: string, children: React.ReactNode }) {
  const { isOver, setNodeRef } = useDroppable({ id })
  return <div ref={setNodeRef} className="kanban-column" style={{ background: isOver ? 'var(--primary-light)' : undefined }}>{children}</div>
}

export default function KanbanBoard({ records, stageField, singular, onStageChange, onUndo }: Props) {
  const { t } = useLocale()
  const navigate = useNavigate()
  const [activeId, setActiveId] = useState<string | null>(null)
  const [showToast, setShowToast] = useState(false)
  const [toastTimer, setToastTimer] = useState<ReturnType<typeof setTimeout> | null>(null)
  const didDrag = useRef(false)

  // Require 8px of movement before starting a drag — allows clicks to pass through
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 8 } })
  )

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

  // Find the active record for drag overlay
  const activeRecord = activeId
    ? records.find(r => (r.id as string) === activeId.split('::')[0])
    : null

  function handleDragStart(event: DragStartEvent) {
    const id = String(event.active.id)
    setActiveId(id)
    didDrag.current = true
  }

  function handleDragEnd(event: DragEndEvent) {
    setActiveId(null)
    const { active, over } = event
    if (!over) return

    const draggableId = String(active.id)
    const [recordId, oldStage] = draggableId.split('::')
    const newStage = String(over.id)

    if (newStage !== oldStage && onStageChange) {
      onStageChange(recordId, newStage, oldStage)

      // Show undo toast
      if (toastTimer) clearTimeout(toastTimer)
      setShowToast(true)
      const timer = setTimeout(() => setShowToast(false), 5000)
      setToastTimer(timer)
    }
  }

  function handleUndoClick() {
    setShowToast(false)
    if (toastTimer) clearTimeout(toastTimer)
    if (onUndo) onUndo()
  }

  return (
    <>
      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragStart={handleDragStart} onDragEnd={handleDragEnd}>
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
              <DroppableColumn key={stage} id={stage}>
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
                    const dragId = `${rec.id as string}::${stage}`
                    return (
                      <DraggableCard key={rec.id as string} id={dragId}>
                        <div
                          className="kanban-card"
                          title={t('drag_to_move')}
                          onClick={() => {
                            // Only navigate if we didn't just drag
                            if (!didDrag.current) {
                              navigate(`/object/${singular}/${rec.id}`)
                            }
                            didDrag.current = false
                          }}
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
                      </DraggableCard>
                    )
                  })}
                  {items.length === 0 && (
                    <div className="kanban-empty">{t('no_items')}</div>
                  )}
                </div>
              </DroppableColumn>
            )
          })}
        </div>

        <DragOverlay>
          {activeRecord ? (
            <div className="kanban-card kanban-card-ghost">
              <div className="kanban-card-title">{getDisplayName(activeRecord)}</div>
              {(getAmount(activeRecord) || getCloseDate(activeRecord) || getCompany(activeRecord)) && (
                <div className="kanban-card-details">
                  {getAmount(activeRecord) && <span className="kanban-card-amount">{getAmount(activeRecord)}</span>}
                  {getCloseDate(activeRecord) && <span className="kanban-card-date">{getCloseDate(activeRecord)}</span>}
                  {getCompany(activeRecord) && <span className="kanban-card-company">{getCompany(activeRecord)}</span>}
                </div>
              )}
            </div>
          ) : null}
        </DragOverlay>
      </DndContext>

      {showToast && (
        <div className="kanban-undo-toast">
          <span>{t('undo_stage_change')}</span>
          <button className="kanban-undo-btn" onClick={handleUndoClick}>{t('undo')}</button>
        </div>
      )}
    </>
  )
}
