import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'
import { IconGripVertical, IconEye, IconEyeOff, IconChevronDown, IconChevronRight } from '@tabler/icons-react'
import {
  DndContext,
  closestCenter,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
} from '@dnd-kit/core'
import type { DragEndEvent } from '@dnd-kit/core'
import {
  SortableContext,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
  arrayMove,
} from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'

interface NavItemData {
  id: string
  key: string
  labelKey: string
  icon: string | null
  route: string | null
  parentId: string | null
  displayOrder: number
  roleFilter: string
  sourceModule: string | null
  isActive: boolean
}

interface NavGroup {
  parent: NavItemData
  children: NavItemData[]
}

function metaFetch(query: string, variables?: Record<string, unknown>) {
  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
  const tokens = localStorage.getItem('bpms_tokens')
  if (!tokens) return Promise.resolve(null)
  let token = ''
  try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return Promise.resolve(null) }
  return fetch(`${API_URL}/metadata`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
    body: JSON.stringify({ query, variables }),
  }).then(r => r.json())
}

/* ── Sortable wrapper for group headers ── */
function SortableGroupItem({
  group,
  expandedGroups,
  toggleGroupExpand,
  toggleActive,
  resolveLabel,
  saving,
  children,
  t,
}: {
  group: NavGroup
  expandedGroups: Set<string>
  toggleGroupExpand: (id: string) => void
  toggleActive: (id: string, active: boolean) => void
  resolveLabel: (item: NavItemData) => string
  saving: boolean
  children: React.ReactNode
  t: (key: string) => string
}) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: group.parent.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
    border: '1px solid var(--border)',
    borderRadius: 8,
    overflow: 'hidden',
    opacity: isDragging ? 0.5 : group.parent.isActive ? 1 : 0.5,
    zIndex: isDragging ? 10 : undefined,
    position: 'relative',
  }

  return (
    <div ref={setNodeRef} style={style}>
      {/* Group header */}
      <div
        style={{
          display: 'flex', alignItems: 'center', gap: 8, padding: '8px 12px',
          background: 'var(--bg-card)', userSelect: 'none',
        }}
      >
        <div
          {...attributes}
          {...listeners}
          style={{ cursor: saving ? 'not-allowed' : 'grab', display: 'flex', alignItems: 'center', flexShrink: 0 }}
        >
          <IconGripVertical size={16} stroke={1.5} style={{ color: 'var(--text-light)' }} />
        </div>
        <div
          style={{ flex: 1, display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer' }}
          onClick={() => toggleGroupExpand(group.parent.id)}
        >
          {expandedGroups.has(group.parent.id)
            ? <IconChevronDown size={14} stroke={2} />
            : <IconChevronRight size={14} stroke={2} />}
          <span style={{ fontWeight: 600, fontSize: 13, textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            {resolveLabel(group.parent)}
          </span>
          <span style={{ fontSize: 11, color: 'var(--text-light)' }}>
            ({group.children.length} {t('items') || 'items'})
          </span>
        </div>
        <button
          className="btn btn-ghost btn-sm"
          onClick={() => toggleActive(group.parent.id, group.parent.isActive)}
          title={group.parent.isActive ? t('nav_visible') : t('nav_hidden')}
          style={{ padding: '2px 6px' }}
        >
          {group.parent.isActive
            ? <IconEye size={16} stroke={1.5} style={{ color: 'var(--success-text)' }} />
            : <IconEyeOff size={16} stroke={1.5} style={{ color: 'var(--text-light)' }} />}
        </button>
      </div>

      {/* Children */}
      {expandedGroups.has(group.parent.id) && children}
    </div>
  )
}

/* ── Sortable wrapper for child items ── */
function SortableChildItem({
  child,
  toggleActive,
  resolveLabel,
  saving,
  t,
}: {
  child: NavItemData
  toggleActive: (id: string, active: boolean) => void
  resolveLabel: (item: NavItemData) => string
  saving: boolean
  t: (key: string) => string
}) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: child.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
    display: 'flex',
    alignItems: 'center',
    gap: 8,
    padding: '6px 12px 6px 28px',
    borderTop: '1px solid var(--border)',
    opacity: isDragging ? 0.5 : child.isActive ? 1 : 0.4,
    background: isDragging ? 'var(--primary-light)' : 'transparent',
    zIndex: isDragging ? 10 : undefined,
    position: 'relative',
  }

  return (
    <div ref={setNodeRef} style={style}>
      <div
        {...attributes}
        {...listeners}
        style={{ cursor: saving ? 'not-allowed' : 'grab', display: 'flex', alignItems: 'center', flexShrink: 0 }}
      >
        <IconGripVertical size={14} stroke={1.5} style={{ color: 'var(--text-light)' }} />
      </div>
      <span style={{ flex: 1, fontSize: 13 }}>{resolveLabel(child)}</span>
      {child.route && <span style={{ fontSize: 11, color: 'var(--text-light)' }}>{child.route}</span>}
      <button
        className="btn btn-ghost btn-sm"
        onClick={() => toggleActive(child.id, child.isActive)}
        title={child.isActive ? t('nav_visible') : t('nav_hidden')}
        style={{ padding: '2px 6px' }}
      >
        {child.isActive
          ? <IconEye size={16} stroke={1.5} style={{ color: 'var(--success-text)' }} />
          : <IconEyeOff size={16} stroke={1.5} style={{ color: 'var(--text-light)' }} />}
      </button>
    </div>
  )
}

export default function SettingsNavigationPage() {
  const { t } = useLocale()
  const [items, setItems] = useState<NavItemData[]>([])
  const [saving, setSaving] = useState(false)
  const [toast, setToast] = useState('')
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set())

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 5 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  )

  const fetchItems = useCallback(async () => {
    const res = await metaFetch('{ navigationItemsAll { id key labelKey icon route parentId displayOrder roleFilter sourceModule isActive } }')
    const navItems = res?.data?.navigationItemsAll || []
    setItems(navItems)
    // Expand all groups by default
    const parentIds = new Set<string>(navItems.filter((i: NavItemData) => !i.parentId && !i.route).map((i: NavItemData) => i.id))
    setExpandedGroups(parentIds)
  }, [])

  useEffect(() => { fetchItems() }, [fetchItems])

  // Build tree: groups (parents with children) + leaf items
  const { groups, leafItems } = buildTree(items)

  const toggleActive = async (id: string, currentActive: boolean) => {
    await metaFetch('mutation { updateNavigationItem }', { id, input: { isActive: !currentActive } })
    setItems(prev => prev.map(i => i.id === id ? { ...i, isActive: !currentActive } : i))
    window.dispatchEvent(new Event('bpms-nav-updated'))
  }

  const toggleGroupExpand = (id: string) => {
    setExpandedGroups(prev => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id); else next.add(id)
      return next
    })
  }

  const showToast = () => {
    setToast(t('nav_order_saved'))
    setTimeout(() => setToast(''), 2000)
  }

  const resolveLabel = (item: NavItemData) => {
    const translated = t(item.labelKey)
    return translated !== item.labelKey ? translated : item.key
  }

  /* ── Handle group reorder ── */
  const handleGroupDragEnd = async (event: DragEndEvent) => {
    const { active, over } = event
    if (!over || active.id === over.id) return

    const oldIndex = groups.findIndex(g => g.parent.id === active.id)
    const newIndex = groups.findIndex(g => g.parent.id === over.id)
    if (oldIndex === -1 || newIndex === -1) return

    const reordered = arrayMove(groups, oldIndex, newIndex)
    const reorderItems = reordered.map((g, i) => ({ id: g.parent.id, displayOrder: (i + 1) * 100 }))

    // Optimistic update
    setItems(prev => {
      const updated = [...prev]
      for (const r of reorderItems) {
        const item = updated.find(i => i.id === r.id)
        if (item) item.displayOrder = r.displayOrder
      }
      return updated.sort((a, b) => a.displayOrder - b.displayOrder)
    })

    setSaving(true)
    await metaFetch('mutation { reorderNavigationItems }', { items: reorderItems })
    setSaving(false)
    showToast()
    window.dispatchEvent(new Event('bpms-nav-updated'))
  }

  /* ── Handle child reorder within a group ── */
  const handleChildDragEnd = async (groupId: string, event: DragEndEvent) => {
    const { active, over } = event
    if (!over || active.id === over.id) return

    const group = groups.find(g => g.parent.id === groupId)
    if (!group) return

    const oldIndex = group.children.findIndex(c => c.id === active.id)
    const newIndex = group.children.findIndex(c => c.id === over.id)
    if (oldIndex === -1 || newIndex === -1) return

    const reordered = arrayMove(group.children, oldIndex, newIndex)
    const reorderItems = reordered.map((c, i) => ({ id: c.id, displayOrder: i + 1 }))

    // Optimistic update
    setItems(prev => {
      const updated = [...prev]
      for (const r of reorderItems) {
        const item = updated.find(i => i.id === r.id)
        if (item) item.displayOrder = r.displayOrder
      }
      return updated
    })

    setSaving(true)
    await metaFetch('mutation { reorderNavigationItems }', { items: reorderItems })
    setSaving(false)
    showToast()
    window.dispatchEvent(new Event('bpms-nav-updated'))
  }

  return (
    <div>
      <h2 style={{ margin: '0 0 4px', fontSize: '18px', fontWeight: 600 }}>{t('navigation')}</h2>
      <p style={{ color: 'var(--text-light)', fontSize: '13px', margin: '0 0 20px' }}>{t('navigation_description')}</p>

      {toast && (
        <div style={{ position: 'fixed', bottom: 24, right: 24, background: 'var(--success-bg)', color: 'var(--success-text)', padding: '8px 16px', borderRadius: 8, fontSize: 13, zIndex: 1000, boxShadow: 'var(--shadow)' }}>
          {toast}
        </div>
      )}

      <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
        {/* Groups with drag-and-drop */}
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragEnd={handleGroupDragEnd}
        >
          <SortableContext
            items={groups.map(g => g.parent.id)}
            strategy={verticalListSortingStrategy}
          >
            {groups.map((group) => (
              <SortableGroupItem
                key={group.parent.id}
                group={group}
                expandedGroups={expandedGroups}
                toggleGroupExpand={toggleGroupExpand}
                toggleActive={toggleActive}
                resolveLabel={resolveLabel}
                saving={saving}
                t={t}
              >
                {/* Nested sortable for children */}
                <DndContext
                  sensors={sensors}
                  collisionDetection={closestCenter}
                  onDragEnd={(e) => handleChildDragEnd(group.parent.id, e)}
                >
                  <SortableContext
                    items={group.children.map(c => c.id)}
                    strategy={verticalListSortingStrategy}
                  >
                    {group.children.map((child) => (
                      <SortableChildItem
                        key={child.id}
                        child={child}
                        toggleActive={toggleActive}
                        resolveLabel={resolveLabel}
                        saving={saving}
                        t={t}
                      />
                    ))}
                  </SortableContext>
                </DndContext>
              </SortableGroupItem>
            ))}
          </SortableContext>
        </DndContext>

        {/* Leaf items (dashboard, inbox, etc.) */}
        {leafItems.length > 0 && (
          <div style={{ border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden', marginTop: 8 }}>
            <div style={{ padding: '8px 12px', background: 'var(--bg-card)', fontWeight: 600, fontSize: 12, textTransform: 'uppercase', letterSpacing: '0.5px', color: 'var(--text-light)' }}>
              {t('other') || 'Other'}
            </div>
            {leafItems.map(item => (
              <div
                key={item.id}
                style={{
                  display: 'flex', alignItems: 'center', gap: 8,
                  padding: '6px 12px 6px 20px',
                  borderTop: '1px solid var(--border)',
                  opacity: item.isActive ? 1 : 0.4,
                }}
              >
                <span style={{ flex: 1, fontSize: 13 }}>{resolveLabel(item)}</span>
                {item.route && <span style={{ fontSize: 11, color: 'var(--text-light)' }}>{item.route}</span>}
                <button
                  className="btn btn-ghost btn-sm"
                  onClick={() => toggleActive(item.id, item.isActive)}
                  style={{ padding: '2px 6px' }}
                >
                  {item.isActive
                    ? <IconEye size={16} stroke={1.5} style={{ color: 'var(--success-text)' }} />
                    : <IconEyeOff size={16} stroke={1.5} style={{ color: 'var(--text-light)' }} />}
                </button>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

function buildTree(items: NavItemData[]): { groups: NavGroup[]; leafItems: NavItemData[] } {
  const parents = items.filter(i => !i.parentId && !i.route).sort((a, b) => a.displayOrder - b.displayOrder)
  const leaves = items.filter(i => !i.parentId && i.route).sort((a, b) => a.displayOrder - b.displayOrder)
  const groups = parents.map(parent => ({
    parent,
    children: items.filter(i => i.parentId === parent.id).sort((a, b) => a.displayOrder - b.displayOrder),
  }))
  return { groups, leafItems: leaves }
}
