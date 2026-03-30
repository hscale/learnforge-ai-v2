import { NavLink, useNavigate, useLocation, Link } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { useLocale } from '../hooks/useLocale'
import { useTheme } from '../hooks/useTheme'
import type { ReactNode } from 'react'
import {
  IconSearch,
  IconSettings,
  IconUser,
  IconBuildingSkyscraper,
  IconTargetArrow,
  IconCheckbox,
  IconNotes,
  IconBolt,
  IconDatabase,
  IconChevronDown,
  IconSun,
  IconMoon,
  IconLanguage,
} from '@tabler/icons-react'

const WORKSPACE_NAV = [
  { labelKey: 'people', path: '/objects/people', icon: IconUser },
  { labelKey: 'companies', path: '/objects/companies', icon: IconBuildingSkyscraper },
  { labelKey: 'opportunities', path: '/objects/opportunities', icon: IconTargetArrow },
  { labelKey: 'tasks', path: '/objects/tasks', icon: IconCheckbox },
  { labelKey: 'notes', path: '/objects/notes', icon: IconNotes },
  { labelKey: 'workflows', path: '/workflows', icon: IconBolt },
]

const OTHER_NAV = [
  { labelKey: 'settings', path: '/settings/data-model', icon: IconSettings },
]

export default function Layout({ children }: { children: ReactNode }) {
  const { logout, user } = useAuth()
  const { t } = useLocale()
  const { theme, toggleTheme } = useTheme()
  const { locale, setLocale } = useLocale()
  const navigate = useNavigate()
  const location = useLocation()

  // Build clickable breadcrumb segments
  const isUUID = (s: string) => /^[0-9a-f]{8}-[0-9a-f]{4}-/i.test(s)
  const pathParts = location.pathname.split('/').filter(Boolean)
  const breadcrumbSegments: { label: string; path: string }[] = []
  let accPath = ''
  for (const part of pathParts) {
    accPath += '/' + part
    // Hide UUID segments (workflow IDs, record IDs) — show "Edit" instead
    if (isUUID(part)) {
      breadcrumbSegments.push({ label: 'Edit', path: accPath })
    } else if (part === 'new') {
      breadcrumbSegments.push({ label: 'New', path: accPath })
    } else {
      const label = part.replace(/-/g, ' ').replace(/\b\w/g, c => c.toUpperCase())
      breadcrumbSegments.push({ label, path: accPath })
    }
  }

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <div className="app-layout">
      <aside className="sidebar">
        <div className="sidebar-brand" onClick={() => navigate('/crm')} style={{ cursor: 'pointer' }}>
          <span style={{ fontSize: '16px' }}>&#9671;</span>
          BPMS
          <IconChevronDown size={12} stroke={2} style={{ marginLeft: 'auto', opacity: 0.4 }} />
        </div>

        {/* Search */}
        <div style={{ padding: '0 8px 8px' }}>
          <button
            className="sidebar-search"
            onClick={() => window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true }))}
          >
            <IconSearch size={14} stroke={1.5} />
            <span>{t('search')}</span>
            <kbd style={{ marginLeft: 'auto', fontSize: '10px', color: 'var(--text-light)', background: 'var(--border)', padding: '1px 4px', borderRadius: '3px' }}>&#8984;K</kbd>
          </button>
        </div>

        <nav className="sidebar-nav">
          <div className="sidebar-section">{t('workspace')}</div>
          {WORKSPACE_NAV.map(item => (
            <NavLink
              key={item.path}
              to={item.path}
              className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
            >
              <item.icon size={16} stroke={1.5} />
              {t(item.labelKey)}
            </NavLink>
          ))}

          <div className="sidebar-section">{t('other')}</div>
          {OTHER_NAV.map(item => (
            <NavLink
              key={item.path}
              to={item.path}
              className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
            >
              <item.icon size={16} stroke={1.5} />
              {t(item.labelKey)}
            </NavLink>
          ))}
        </nav>

        <div className="sidebar-footer">
          <button className="theme-toggle" onClick={toggleTheme}>
            {theme === 'light' ? <IconMoon size={14} stroke={1.5} /> : <IconSun size={14} stroke={1.5} />}
            {theme === 'light' ? 'Dark' : 'Light'}
          </button>
          <select
            className="locale-select"
            value={locale}
            onChange={e => setLocale(e.target.value as 'en' | 'vi')}
          >
            <option value="en">EN</option>
            <option value="vi">VI</option>
          </select>
        </div>
      </aside>
      <div className="main-area">
        <header className="topbar">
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
          <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
            {user && <span style={{ fontSize: '12px', color: 'var(--text-light)' }}>{user.firstName}</span>}
            <button className="btn btn-ghost" style={{ fontSize: '12px', padding: '4px 8px' }} onClick={handleLogout}>{t('logout')}</button>
          </div>
        </header>
        <main className={`content${location.pathname.match(/^\/workflows\/.+/) ? ' content-fullscreen' : ''}`}>{children}</main>
      </div>
    </div>
  )
}
