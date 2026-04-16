import { NavLink, useNavigate, useLocation, Link } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { useInboxCount } from '../hooks/useInboxCount'
import { useLocale } from '../hooks/useLocale'
import { useTheme } from '../hooks/useTheme'
import { useState, useEffect, useMemo, useCallback, useRef } from 'react'
import type { ReactNode } from 'react'
import NotificationBell from './NotificationBell'
import AIChatPanel from './AIChatPanel'
import FloatingChatBar from './FloatingChatBar'
import TascoLogo from './TascoLogo'
import MobileBottomNav from './MobileBottomNav'
import {
  IconSearch,
  IconSettings,
  IconBolt,
  IconChevronDown,
  IconChevronRight,
  IconMenu2,
  IconX,
  IconDatabase,
  IconUser,
  IconSun,
  IconMoon,
  IconLanguage,
  IconLogout,
  IconUserCircle,
  IconBuildingSkyscraper,
  IconTargetArrow,
  IconCheckbox,
  IconNotes,
  IconUsers,
  IconBuilding,
  IconCalendarOff,
  IconClock,
  IconCash,
  IconBriefcase,
  IconLayoutList,
  IconFlag,
  IconSubtask,
  IconClockHour4,
  IconAlertTriangle,
  IconUsersGroup,
  IconGitPullRequest,
  IconFileInvoice,
  IconCreditCard,
  IconReceipt,
  IconBuildingBank,
  IconChartPie,
  IconPackage,
  IconBuildingWarehouse,
  IconArrowsExchange,
  IconShoppingCart,
  IconTruck,
  IconFileText,
  IconFolder,
  IconCircleCheck,
  IconTemplate,
  IconTicket,
  IconBook,
  IconStar,
  IconBuildingStore,
  IconFileCheck,
  IconFileSearch,
  IconSpeakerphone,
  IconUserPlus,
  IconMail,
  IconTrendingUp,
  IconInbox,
  IconCheck,
  IconLayoutDashboard,
} from '@tabler/icons-react'

// SVG icon component for navigation items (renders SVG path from DB)
function NavIcon({ path, size = 16 }: { path?: string | null; size?: number }) {
  if (!path) return <IconDatabase size={size} stroke={1.5} style={{ flexShrink: 0 }} />
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor"
         strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" style={{ flexShrink: 0 }}>
      <path d={path} />
    </svg>
  )
}

// Map Tabler icon names to components (still needed for objects without nav items)
const ICON_MAP: Record<string, React.ComponentType<{ size?: number; stroke?: number }>> = {
  IconUser, IconBuildingSkyscraper, IconTargetArrow, IconCheckbox, IconNotes,
  IconUsers, IconBuilding, IconCalendarOff, IconClock, IconCash,
  IconBriefcase, IconLayoutList, IconFlag, IconSubtask, IconClockHour4,
  IconAlertTriangle, IconUsersGroup, IconGitPullRequest,
  IconFileInvoice, IconCreditCard, IconReceipt, IconBuildingBank, IconChartPie,
  IconPackage, IconBuildingWarehouse, IconArrowsExchange, IconShoppingCart, IconTruck,
  IconFileText, IconFolder, IconCircleCheck, IconTemplate,
  IconTicket, IconBook, IconStar,
  IconBuildingStore, IconFileCheck, IconFileSearch,
  IconSpeakerphone, IconUserPlus, IconMail, IconTrendingUp,
  IconFileSignature: IconFileCheck,
  IconFileQuestion: IconFileSearch,
}

function getIcon(iconName: string | null): React.ComponentType<{ size?: number; stroke?: number }> {
  if (iconName && ICON_MAP[iconName]) return ICON_MAP[iconName]
  return IconDatabase
}

// Navigation item from metadata API
interface NavItem {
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

// Build tree from flat list
function buildNavTree(items: NavItem[]): { item: NavItem; children: NavItem[] }[] {
  const topLevel = items.filter(i => !i.parentId).sort((a, b) => a.displayOrder - b.displayOrder)
  return topLevel.map(parent => ({
    item: parent,
    children: items.filter(i => i.parentId === parent.id).sort((a, b) => a.displayOrder - b.displayOrder),
  }))
}

const BREADCRUMB_KEYS: Record<string, string> = {
  'settings': 'settings',
  'data-model': 'data_model',
  'apis': 'apis_webhooks',
  'crm': 'dashboard',
  'objects': 'objects',
  'workflows': 'workflows',
}

// Convert camelCase to snake_case for i18n key lookup
function camelToSnakeKey(s: string): string {
  return s.replace(/([A-Z])/g, '_$1').toLowerCase().replace(/^_/, '')
}

interface UserWorkspace {
  id: string
  displayName: string
  logo: string | null
  role: string
}

interface MetaObject {
  nameSingular: string
  namePlural: string
  labelPlural: string
  icon: string | null
  moduleName: string | null
  isActive: boolean
}

export default function Layout({ children }: { children: ReactNode }) {
  const { logout, user, isPlatformAdmin } = useAuth()
  const { locale, setLocale, t, languages } = useLocale()
  const { theme, setTheme } = useTheme()
  const inboxCounts = useInboxCount()
  const navigate = useNavigate()
  const location = useLocation()

  // User menu dropdown
  const [userMenuOpen, setUserMenuOpen] = useState(false)
  const userMenuRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (userMenuRef.current && !userMenuRef.current.contains(e.target as Node)) setUserMenuOpen(false)
    }
    document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [])

  // Workspace switcher state
  const [workspaces, setWorkspaces] = useState<UserWorkspace[]>([])
  const [currentWs, setCurrentWs] = useState<string>('')
  const [wsLogo, setWsLogo] = useState<string>('')
  const [wsDropdownOpen, setWsDropdownOpen] = useState(false)

  useEffect(() => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return }
    if (!token) return

    // Fetch workspaces
    fetch(`${API_URL}/graphql`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ listUserWorkspaces { id displayName logo role } }' }),
    })
      .then(r => r.json())
      .then(d => {
        const wsList = d?.data?.listUserWorkspaces || []
        setWorkspaces(wsList)
      })
      .catch(() => {})

    // Fetch current workspace
    fetch(`${API_URL}/graphql`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ currentWorkspace { id displayName logo } }' }),
    })
      .then(r => r.json())
      .then(d => {
        setCurrentWs(d?.data?.currentWorkspace?.displayName || '')
        setWsLogo(d?.data?.currentWorkspace?.logo || '')
      })
      .catch(() => {})
  }, [])

  const handleSwitchWorkspace = async (wsId: string) => {
    setWsDropdownOpen(false)
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return }

    try {
      // Call switchWorkspace to update default and get new login token
      const res = await fetch(`${API_URL}/graphql`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({
          query: 'mutation($workspaceId: String!) { switchWorkspace(workspaceId: $workspaceId) { loginToken { token } } }',
          variables: { workspaceId: wsId },
        }),
      })
      const data = await res.json()
      const loginToken = data?.data?.switchWorkspace?.loginToken?.token
      if (!loginToken) return

      // Exchange login token for new access tokens (with new workspace context)
      const tokenRes = await fetch(`${API_URL}/graphql`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          query: 'mutation($loginToken: String!) { getAccessTokensFromLoginToken(loginToken: $loginToken) { tokens { accessToken { token expiresAt } refreshToken { token } } } }',
          variables: { loginToken },
        }),
      })
      const tokenData = await tokenRes.json()
      const newTokens = tokenData?.data?.getAccessTokensFromLoginToken?.tokens
      if (newTokens) {
        localStorage.setItem('bpms_tokens', JSON.stringify(newTokens))
        window.location.href = '/ai'
      }
    } catch {
      // ignore
    }
  }

  // Mobile sidebar state
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const [aiChatOpen, setAiChatOpen] = useState(false)
  const isAiHomePage = location.pathname === '/ai'

  // Global keyboard shortcut: Cmd/Ctrl+Shift+A for AI chat
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.shiftKey && e.key === 'a') {
        e.preventDefault()
        setAiChatOpen(prev => !prev)
      }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [])

  // Close mobile menu on route change
  useEffect(() => {
    setMobileMenuOpen(false)
  }, [location.pathname])

  // Close mobile menu on Escape
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        if (wsDropdownOpen) setWsDropdownOpen(false)
        if (mobileMenuOpen) setMobileMenuOpen(false)
      }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [mobileMenuOpen])

  // Prevent body scroll when mobile menu is open
  useEffect(() => {
    if (mobileMenuOpen) {
      document.body.style.overflow = 'hidden'
    } else {
      document.body.style.overflow = ''
    }
    return () => { document.body.style.overflow = '' }
  }, [mobileMenuOpen])

  const closeMobileMenu = useCallback(() => setMobileMenuOpen(false), [])

  // Dynamic sidebar: fetch navigation items from metadata
  const [navItems, setNavItems] = useState<NavItem[]>([])
  const [objects, setObjects] = useState<MetaObject[]>([])
  const [collapsedModules, setCollapsedModules] = useState<Set<string>>(new Set())

  useEffect(() => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return }
    if (!token) return

    // Fetch navigation items
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ navigationItems { id key labelKey icon route parentId displayOrder roleFilter sourceModule isActive } }' }),
    })
      .then(r => r.json())
      .then(d => setNavItems(d?.data?.navigationItems || []))
      .catch(() => {})

    // Still fetch objects for module groups that don't have explicit nav items
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ objects { edges { node { nameSingular namePlural labelPlural icon moduleName isActive } } } }' }),
    })
      .then(r => r.json())
      .then(d => {
        const objs = (d?.data?.objects?.edges || [])
          .map((e: any) => e.node as MetaObject)
          .filter((o: MetaObject) => o.isActive && o.nameSingular !== 'member')
        setObjects(objs)
      })
      .catch(() => {})
  }, [location.pathname])

  // Re-fetch nav items when navigation is updated (e.g. from SettingsNavigationPage)
  useEffect(() => {
    const handler = () => {
      const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
      const tokens = localStorage.getItem('bpms_tokens')
      if (!tokens) return
      let token = ''
      try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return }
      if (!token) return
      fetch(`${API_URL}/metadata`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({ query: '{ navigationItems { id key labelKey icon route parentId displayOrder roleFilter sourceModule isActive } }' }),
      })
        .then(r => r.json())
        .then(d => setNavItems(d?.data?.navigationItems || []))
        .catch(() => {})
    }
    window.addEventListener('bpms-nav-updated', handler)
    return () => window.removeEventListener('bpms-nav-updated', handler)
  }, [])

  // Build navigation tree from items (filter out items already in hardcoded top section)
  const HIDDEN_ROUTES = new Set(['/dashboard', '/tasks'])
  const navTree = useMemo(() => buildNavTree(navItems.filter(i => !i.route || !HIDDEN_ROUTES.has(i.route))), [navItems])

  // Build module groups from objects (fallback for modules without nav items)
  const moduleGroups = useMemo(() => {
    // Get modules that already have navigation items
    const modulesWithNav = new Set(navItems.filter(i => i.sourceModule).map(i => i.sourceModule!))
    const MODULE_ORDER = ['crm', 'hrm', 'project', 'finance', 'inventory', 'document', 'helpdesk', 'procurement', 'marketing']

    const groups: Record<string, MetaObject[]> = {}
    for (const obj of objects) {
      const mod = obj.moduleName || '_custom'
      // Skip modules that have explicit nav items
      if (modulesWithNav.has(mod)) continue
      if (!groups[mod]) groups[mod] = []
      groups[mod].push(obj)
    }
    const sorted = MODULE_ORDER.filter(m => groups[m])
    const custom = Object.keys(groups).filter(m => !MODULE_ORDER.includes(m))
    return [...sorted, ...custom].map(m => ({ module: m, labelKey: m === '_custom' ? 'custom' : m, objects: groups[m] }))
  }, [objects, navItems])

  const toggleModule = (mod: string) => {
    setCollapsedModules(prev => {
      const next = new Set(prev)
      if (next.has(mod)) next.delete(mod)
      else next.add(mod)
      return next
    })
  }

  // Build clickable breadcrumb segments
  const isUUID = (s: string) => /^[0-9a-f]{8}-[0-9a-f]{4}-/i.test(s)
  const pathParts = location.pathname.split('/').filter(Boolean)
  const breadcrumbSegments: { label: string; path: string }[] = []
  let accPath = ''
  for (const part of pathParts) {
    accPath += '/' + part
    // Hide UUID segments (workflow IDs, record IDs) — show "Edit" instead
    if (isUUID(part)) {
      breadcrumbSegments.push({ label: t('edit'), path: accPath })
    } else if (part === 'new') {
      breadcrumbSegments.push({ label: t('new_item'), path: accPath })
    } else {
      const bKey = BREADCRUMB_KEYS[part]
      const label = bKey ? t(bKey) : part.replace(/-/g, ' ').replace(/\b\w/g, c => c.toUpperCase())
      breadcrumbSegments.push({ label, path: accPath })
    }
  }

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  // Sidebar content shared between desktop and mobile
  const sidebarContent = (
    <>
      <div className="sidebar-brand">
        <div
          onClick={() => { navigate('/learnforge'); closeMobileMenu() }}
          style={{ cursor: 'pointer', display: 'flex', alignItems: 'center', gap: '8px', width: '100%' }}
        >
          <TascoLogo height={18} style={{ flexShrink: 0 }} />
          <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', flex: 1, fontSize: '12px', color: 'var(--text-light)' }}>
            LearnForge
          </span>
        </div>
      </div>

      {/* Search */}
      <div style={{ padding: '0 8px 8px' }}>
        <button
          className="sidebar-search"
          onClick={() => { closeMobileMenu(); window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true })) }}
        >
          <IconSearch size={14} stroke={1.5} />
          <span>{t('search')}</span>
          <kbd style={{ marginLeft: 'auto', fontSize: '10px', color: 'var(--text-light)', background: 'var(--border)', padding: '1px 4px', borderRadius: '3px' }}>&#8984;K</kbd>
        </button>
      </div>

      <nav className="sidebar-nav">
        {/* AI Chat (home) — always first */}
        <NavLink to="/ai" className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" style={{ flexShrink: 0 }}>
            <rect x="3" y="4" width="18" height="12" rx="3" />
            <circle cx="9" cy="10" r="1.5" fill="currentColor" stroke="none" />
            <circle cx="15" cy="10" r="1.5" fill="currentColor" stroke="none" />
            <path d="M9 20l3-4 3 4" />
          </svg>
          <span className="nav-label">{t('ai_home')}</span>
        </NavLink>
        {/* Dashboard + Inbox — always visible */}
        <NavLink to="/dashboard" className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}>
          <IconLayoutDashboard size={16} stroke={1.5} style={{ flexShrink: 0 }} />
          <span className="nav-label">{t('dashboard')}</span>
        </NavLink>
        <NavLink to="/tasks" className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}>
          <IconInbox size={16} stroke={1.5} style={{ flexShrink: 0 }} />
          <span className="nav-label">{t('my_tasks')}</span>
          {inboxCounts.total > 0 && (
            <span className="sidebar-badge">{inboxCounts.total}</span>
          )}
        </NavLink>
        <NavLink to="/tasks?type=workflow_approval" className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}>
          <IconCheck size={16} stroke={1.5} style={{ flexShrink: 0 }} />
          <span className="nav-label">{t('pending_approvals')}</span>
          {inboxCounts.approvals > 0 && (
            <span className="sidebar-badge">{inboxCounts.approvals}</span>
          )}
        </NavLink>
        {inboxCounts.overdue > 0 && (
          <NavLink to="/tasks?filter=overdue" className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}>
            <IconAlertTriangle size={16} stroke={1.5} style={{ flexShrink: 0 }} />
            <span className="nav-label">{t('overdue')}</span>
            <span className="sidebar-badge sidebar-badge--danger">{inboxCounts.overdue}</span>
          </NavLink>
        )}

        {/* LearnForge AI — Course Generation */}
        <NavLink to="/learnforge" className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
            <path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z" />
            <path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z" />
          </svg>
          <span className="nav-label">LearnForge AI</span>
        </NavLink>

        {/* Integration Hub — W5H Dashboard */}
        <NavLink to="/learnforge/dashboard" className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
            <path d="M3 3h7v9H3V3z" />
            <path d="M14 3h7v5h-7V3z" />
            <path d="M14 12h7v9h-7v-9z" />
            <path d="M3 16h7v5H3v-5z" />
          </svg>
          <span className="nav-label">Integration Hub</span>
        </NavLink>

        {/* Navigation items from metadata */}
        {navTree.map(({ item, children }) => {
          // Items with children are collapsible groups (modules)
          if (children.length > 0) {
            const isCollapsed = collapsedModules.has(item.key)
            return (
              <div key={item.key}>
                <div
                  className="sidebar-section"
                  onClick={() => toggleModule(item.key)}
                  style={{ cursor: 'pointer', display: 'flex', alignItems: 'center', gap: '4px', userSelect: 'none' }}
                >
                  {isCollapsed ? <IconChevronRight size={10} stroke={2} style={{ flexShrink: 0 }} /> : <IconChevronDown size={10} stroke={2} style={{ flexShrink: 0 }} />}
                  <span style={{ opacity: 0.5, fontSize: '8px', lineHeight: 1 }}>&bull;</span>
                  {t(item.labelKey) !== item.labelKey ? t(item.labelKey) : item.labelKey}
                </div>
                {!isCollapsed && children.map(child => {
                  // For object nav items, prefer label from metadata (labelPlural)
                  const objectPlural = child.route?.replace('/objects/', '')
                  const objectMeta = objectPlural ? objects?.find(o => o.namePlural === objectPlural) : null
                  const childLabel = objectMeta?.labelPlural || (t(child.labelKey) !== child.labelKey ? t(child.labelKey) : child.labelKey)
                  return (
                  <NavLink
                    key={child.key}
                    to={child.route || '#'}
                    className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
                    title={childLabel}
                  >
                    <NavIcon path={child.icon} />
                    <span className="nav-label">{childLabel}</span>
                  </NavLink>
                  )
                })}
              </div>
            )
          }
          // Leaf items (Dashboard, Workflows, Settings)
          if (!item.route) return null
          const leafPlural = item.route?.replace('/objects/', '')
          const leafMeta = item.route?.startsWith('/objects/') ? objects?.find(o => o.namePlural === leafPlural) : null
          const leafLabel = leafMeta?.labelPlural || (t(item.labelKey) !== item.labelKey ? t(item.labelKey) : item.labelKey)
          return (
            <NavLink
              key={item.key}
              to={item.route}
              className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
              title={leafLabel}
            >
              <NavIcon path={item.icon} />
              <span className="nav-label">{leafLabel}</span>
            </NavLink>
          )
        })}

        {/* Fallback: module groups from objects (for modules without explicit nav items) */}
        {moduleGroups.map(group => {
          const isCollapsed = collapsedModules.has(group.module)
          return (
            <div key={group.module}>
              <div
                className="sidebar-section"
                onClick={() => toggleModule(group.module)}
                style={{ cursor: 'pointer', display: 'flex', alignItems: 'center', gap: '4px', userSelect: 'none' }}
              >
                {isCollapsed ? <IconChevronRight size={10} stroke={2} style={{ flexShrink: 0 }} /> : <IconChevronDown size={10} stroke={2} style={{ flexShrink: 0 }} />}
                <span style={{ opacity: 0.5, fontSize: '8px', lineHeight: 1 }}>&bull;</span>
                {(() => { const k = `module_${group.module}`; const v = t(k); return v !== k ? v : t(group.labelKey) })()}
              </div>
              {!isCollapsed && group.objects.map(obj => {
                const ObjIcon = getIcon(obj.icon)
                const snakeKey = camelToSnakeKey(obj.namePlural)
                const translated = t(snakeKey)
                const label = (translated !== snakeKey) ? translated : obj.labelPlural
                return (
                  <NavLink
                    key={obj.namePlural}
                    to={`/objects/${obj.namePlural}`}
                    className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
                    title={label}
                  >
                    <ObjIcon size={16} stroke={1.5} style={{ flexShrink: 0 }} />
                    <span className="nav-label">{label}</span>
                  </NavLink>
                )
              })}
            </div>
          )
        })}
      </nav>

      {/* Platform admin link (only for platform admins) */}
      {isPlatformAdmin && (
        <div style={{ padding: '8px 12px', flexShrink: 0 }}>
          <NavLink
            to="/platform"
            className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
            style={{ fontSize: 12, color: 'var(--primary)' }}
          >
            <IconSettings size={16} stroke={1.5} style={{ flexShrink: 0 }} />
            <span className="nav-label">{t('platform_admin')}</span>
          </NavLink>
        </div>
      )}

      {/* User profile section at sidebar bottom */}
      <div className="sidebar-user-section">
        <div className="sidebar-user-divider" />
        <button
          className="sidebar-user-btn"
          onClick={() => { closeMobileMenu(); navigate('/settings/profile') }}
          title={user?.email || ''}
        >
          <div className="sidebar-user-avatar">
            {user?.firstName?.[0]?.toUpperCase() || 'U'}
          </div>
          <div className="sidebar-user-info nav-label">
            <span className="sidebar-user-name">{user?.firstName} {user?.lastName}</span>
            <span className="sidebar-user-email">{user?.email}</span>
          </div>
        </button>
        <div className="sidebar-user-actions">
          <button
            className="sidebar-user-action"
            onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
            title={theme === 'dark' ? t('theme_light') : t('theme_dark')}
          >
            {theme === 'dark' ? <IconSun size={16} stroke={1.5} /> : <IconMoon size={16} stroke={1.5} />}
          </button>
          <button
            className="sidebar-user-action"
            onClick={() => { closeMobileMenu(); navigate('/settings') }}
            title={t('settings')}
          >
            <IconSettings size={16} stroke={1.5} />
          </button>
          <button
            className="sidebar-user-action sidebar-user-action--danger"
            onClick={() => { closeMobileMenu(); handleLogout() }}
            title={t('logout')}
          >
            <IconLogout size={16} stroke={1.5} />
          </button>
        </div>
      </div>
    </>
  )

  // Handle floating chat bar send — open panel and send message
  const handleFloatingChatSend = useCallback((message: string) => {
    setAiChatOpen(true)
    // Dispatch event so AIChatPanel can pick it up
    setTimeout(() => {
      window.dispatchEvent(new CustomEvent('bpms-ai-send', { detail: message }))
    }, 100)
  }, [])

  return (
    <div className="app-layout">
      {/* Desktop sidebar — collapsed by default */}
      <aside className="sidebar sidebar-desktop sidebar-collapsed">
        {sidebarContent}
      </aside>

      {/* Mobile menu overlay (triggered by bottom nav Menu) */}
      {mobileMenuOpen && (
        <div className="mobile-sidebar-backdrop" onClick={closeMobileMenu} />
      )}
      <aside className={`sidebar sidebar-mobile${mobileMenuOpen ? ' open' : ''}`}>
        <button className="mobile-sidebar-close" onClick={closeMobileMenu} aria-label="Close menu">
          <IconX size={20} stroke={2} />
        </button>
        {sidebarContent}
      </aside>

      <div className="main-area">
        <header className="topbar topbar-desktop">
          <div className="topbar-left">
            <nav className="breadcrumb">
              {breadcrumbSegments.map((seg, idx) => (
                <span key={seg.path}>
                  {idx > 0 && <span className="breadcrumb-separator">/</span>}
                  {idx < breadcrumbSegments.length - 1 ? (
                    <Link to={seg.path} className="breadcrumb-segment">{seg.label}</Link>
                  ) : (
                    <span className="breadcrumb-segment active">{seg.label}</span>
                  )}
                </span>
              ))}
            </nav>
          </div>
          <div className="topbar-right">
            {!isAiHomePage && (
              <button
                className={`topbar-icon-btn${aiChatOpen ? ' topbar-icon-btn-active' : ''}`}
                onClick={() => setAiChatOpen(prev => !prev)}
                title={`AI Assistant (${navigator.platform.includes('Mac') ? '⌘' : 'Ctrl'}⇧A)`}
              >
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                  <rect x="3" y="4" width="18" height="12" rx="3" />
                  <circle cx="9" cy="10" r="1.5" fill="currentColor" stroke="none" />
                  <circle cx="15" cy="10" r="1.5" fill="currentColor" stroke="none" />
                  <path d="M9 20l3-4 3 4" />
                </svg>
              </button>
            )}
            <NotificationBell />
            <div className="user-menu-wrapper" ref={userMenuRef}>
              <button
                className="user-avatar-btn"
                onClick={() => setUserMenuOpen(!userMenuOpen)}
                title={user?.email || ''}
              >
                <div className="user-avatar">
                  {user?.firstName?.[0]?.toUpperCase() || 'U'}
                </div>
              </button>
              {userMenuOpen && (
                <div className="user-menu-dropdown">
                  <div className="user-menu-header">
                    <div className="user-menu-name">{user?.firstName} {user?.lastName}</div>
                    <div className="user-menu-email">{user?.email}</div>
                  </div>
                  <div className="user-menu-divider" />
                  <button className="user-menu-item" onClick={() => { setUserMenuOpen(false); navigate('/settings/profile') }}>
                    <IconUserCircle size={16} stroke={1.5} />
                    <span>{t('profile')}</span>
                  </button>
                  <button className="user-menu-item" onClick={() => { setUserMenuOpen(false); navigate('/settings') }}>
                    <IconSettings size={16} stroke={1.5} />
                    <span>{t('settings')}</span>
                  </button>
                  <div className="user-menu-divider" />
                  <button className="user-menu-item" onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}>
                    {theme === 'dark' ? <IconSun size={16} stroke={1.5} /> : <IconMoon size={16} stroke={1.5} />}
                    <span>{theme === 'dark' ? t('theme_light') : t('theme_dark')}</span>
                  </button>
                  <button className="user-menu-item" onClick={() => {
                    const langs = languages.length > 0 ? languages.map((l: any) => l.code) : ['en', 'vi']
                    const idx = langs.indexOf(locale)
                    setLocale(langs[(idx + 1) % langs.length])
                  }}>
                    <IconLanguage size={16} stroke={1.5} />
                    <span>{locale.toUpperCase()} → {(() => {
                      const langs = languages.length > 0 ? languages.map((l: any) => l.code) : ['en', 'vi']
                      const idx = langs.indexOf(locale)
                      return langs[(idx + 1) % langs.length].toUpperCase()
                    })()}</span>
                  </button>
                  {workspaces.length > 1 && (
                    <>
                      <div className="user-menu-divider" />
                      <div style={{ padding: '4px 14px 2px', fontSize: 11, color: 'var(--text-light)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
                        {t('workspaces_title') || 'Workspaces'}
                      </div>
                      {workspaces.map(ws => (
                        <button
                          key={ws.id}
                          className={`user-menu-item${ws.displayName === currentWs ? ' user-menu-item--active' : ''}`}
                          onClick={() => {
                            if (ws.displayName !== currentWs) { setUserMenuOpen(false); handleSwitchWorkspace(ws.id) }
                          }}
                        >
                          <div style={{ width: 16, height: 16, borderRadius: '50%', background: 'var(--primary-light)', display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 9, fontWeight: 700, flexShrink: 0 }}>
                            {ws.displayName?.[0]?.toUpperCase() || 'W'}
                          </div>
                          <span style={{ flex: 1 }}>{ws.displayName}</span>
                          {ws.displayName === currentWs && <IconCheck size={14} stroke={2} style={{ color: 'var(--success-text)', flexShrink: 0 }} />}
                        </button>
                      ))}
                    </>
                  )}
                  <div className="user-menu-divider" />
                  <button className="user-menu-item user-menu-item--danger" onClick={() => { setUserMenuOpen(false); handleLogout() }}>
                    <IconLogout size={16} stroke={1.5} />
                    <span>{t('logout')}</span>
                  </button>
                </div>
              )}
            </div>
          </div>
        </header>
        <main className={`content${location.pathname.match(/^\/workflows\/.+/) ? ' content-fullscreen' : ''}${isAiHomePage ? ' content-ai-home' : ''}`}>{children}</main>
      </div>
      {/* AI side panel (non-AI-home pages only) */}
      {!isAiHomePage && aiChatOpen && <AIChatPanel isOpen={aiChatOpen} onClose={() => setAiChatOpen(false)} />}
      {/* Floating chat bar on non-AI pages (desktop only, hidden on mobile) */}
      {!isAiHomePage && !aiChatOpen && (
        <FloatingChatBar onSend={handleFloatingChatSend} />
      )}
      {/* Mobile bottom nav */}
      <MobileBottomNav onMenuToggle={() => setMobileMenuOpen(prev => !prev)} />
    </div>
  )
}
