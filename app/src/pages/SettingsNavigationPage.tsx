import { useState, useEffect, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'
import { IconGripVertical, IconEye, IconEyeOff, IconChevronDown, IconChevronRight } from '@tabler/icons-react'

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

export default function SettingsNavigationPage() {
  const { t } = useLocale()
  const [items, setItems] = useState<NavItemData[]>([])
  const [saving, setSaving] = useState(false)
  const [toast, setToast] = useState('')
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set())
  const [dragItem, setDragItem] = useState<string | null>(null)

  const fetchItems = useCallback(async () => {
    const res = await metaFetch('{ navigationItemsAll { id key labelKey icon route parentId displayOrder roleFilter sourceModule isActive } }')
    const navItems = res?.data?.navigationItemsAll || []
    setItems(navItems)
    // Expand all groups by default
    const parentIds = new Set(navItems.filter((i: NavItemData) => !i.parentId && !i.route).map((i: NavItemData) => i.id))
    setExpandedGroups(parentIds)
  }, [])

  useEffect(() => { fetchItems() }, [fetchItems])

  // Build tree: groups (parents with children) + leaf items
  const { groups, leafItems } = buildTree(items)

  const toggleActive = async (id: string, currentActive: boolean) => {
    await metaFetch('mutation { updateNavigationItem }', { id, input: { isActive: !currentActive } })
    setItems(prev => prev.map(i => i.id === id ? { ...i, isActive: !currentActive } : i))
  }

  const toggleGroupExpand = (id: string) => {
    setExpandedGroups(prev => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id); else next.add(id)
      return next
    })
  }

  // Move group up/down
  const moveGroup = async (idx: number, dir: -1 | 1) => {
    const newIdx = idx + dir
    if (newIdx < 0 || newIdx >= groups.length) return
    const newGroups = [...groups]
    ;[newGroups[idx], newGroups[newIdx]] = [newGroups[newIdx], newGroups[idx]]
    // Update display orders
    const reorderItems = newGroups.map((g, i) => ({ id: g.parent.id, displayOrder: (i + 1) * 100 }))
    setSaving(true)
    await metaFetch('mutation { reorderNavigationItems }', { items: reorderItems })
    setItems(prev => {
      const updated = [...prev]
      for (const r of reorderItems) {
        const item = updated.find(i => i.id === r.id)
        if (item) item.displayOrder = r.displayOrder
      }
      return updated.sort((a, b) => a.displayOrder - b.displayOrder)
    })
    setSaving(false)
    showToast()
  }

  // Move child up/down within group
  const moveChild = async (groupIdx: number, childIdx: number, dir: -1 | 1) => {
    const group = groups[groupIdx]
    const newChildIdx = childIdx + dir
    if (newChildIdx < 0 || newChildIdx >= group.children.length) return
    const newChildren = [...group.children]
    ;[newChildren[childIdx], newChildren[newChildIdx]] = [newChildren[newChildIdx], newChildren[childIdx]]
    const reorderItems = newChildren.map((c, i) => ({ id: c.id, displayOrder: i + 1 }))
    setSaving(true)
    await metaFetch('mutation { reorderNavigationItems }', { items: reorderItems })
    setItems(prev => {
      const updated = [...prev]
      for (const r of reorderItems) {
        const item = updated.find(i => i.id === r.id)
        if (item) item.displayOrder = r.displayOrder
      }
      return updated
    })
    setSaving(false)
    showToast()
  }

  const showToast = () => {
    setToast(t('nav_order_saved'))
    setTimeout(() => setToast(''), 2000)
  }

  const resolveLabel = (item: NavItemData) => {
    const translated = t(item.labelKey)
    return translated !== item.labelKey ? translated : item.key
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
        {groups.map((group, gIdx) => (
          <div key={group.parent.id} style={{ border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden', opacity: group.parent.isActive ? 1 : 0.5 }}>
            {/* Group header */}
            <div
              style={{
                display: 'flex', alignItems: 'center', gap: 8, padding: '8px 12px',
                background: 'var(--bg-card)', cursor: 'pointer', userSelect: 'none',
              }}
            >
              <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                <button className="btn btn-ghost" style={{ padding: 0, minWidth: 0, lineHeight: 1 }} onClick={() => moveGroup(gIdx, -1)} disabled={gIdx === 0 || saving}>▲</button>
                <button className="btn btn-ghost" style={{ padding: 0, minWidth: 0, lineHeight: 1 }} onClick={() => moveGroup(gIdx, 1)} disabled={gIdx === groups.length - 1 || saving}>▼</button>
              </div>
              <div style={{ flex: 1, display: 'flex', alignItems: 'center', gap: 8 }} onClick={() => toggleGroupExpand(group.parent.id)}>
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
            {expandedGroups.has(group.parent.id) && group.children.map((child, cIdx) => (
              <div
                key={child.id}
                style={{
                  display: 'flex', alignItems: 'center', gap: 8,
                  padding: '6px 12px 6px 44px',
                  borderTop: '1px solid var(--border)',
                  opacity: child.isActive ? 1 : 0.4,
                  background: dragItem === child.id ? 'var(--primary-light)' : 'transparent',
                  transition: 'background 0.1s',
                }}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                  <button className="btn btn-ghost" style={{ padding: 0, minWidth: 0, lineHeight: 1, fontSize: 10 }} onClick={() => moveChild(gIdx, cIdx, -1)} disabled={cIdx === 0 || saving}>▲</button>
                  <button className="btn btn-ghost" style={{ padding: 0, minWidth: 0, lineHeight: 1, fontSize: 10 }} onClick={() => moveChild(gIdx, cIdx, 1)} disabled={cIdx === group.children.length - 1 || saving}>▼</button>
                </div>
                <IconGripVertical size={14} stroke={1.5} style={{ color: 'var(--text-light)', flexShrink: 0 }} />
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
            ))}
          </div>
        ))}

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
