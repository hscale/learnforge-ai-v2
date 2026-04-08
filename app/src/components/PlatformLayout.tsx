import { useState } from 'react'
import { NavLink, Outlet, useNavigate, useLocation } from 'react-router-dom'
import { useLocale } from '../hooks/useLocale'
import { useTheme } from '../hooks/useTheme'
import {
  IconLayoutDashboard,
  IconBuilding,
  IconUsers,
  IconSettings,
  IconArrowLeft,
  IconSun,
  IconMoon,
  IconLanguage,
  IconShieldLock,
  IconMenu2,
  IconX,
} from '@tabler/icons-react'

export default function PlatformLayout() {
  const { t } = useLocale()
  const { theme, toggleTheme } = useTheme()
  const { toggleLocale, locale } = useLocale()
  const navigate = useNavigate()
  const location = useLocation()
  const [sidebarOpen, setSidebarOpen] = useState(false)

  const navItems = [
    { to: '/platform', label: t('platform_dashboard'), icon: IconLayoutDashboard, end: true },
    { to: '/platform/workspaces', label: t('workspaces'), icon: IconBuilding },
    { to: '/platform/users', label: t('users'), icon: IconUsers },
    { to: '/platform/settings', label: t('platform_settings'), icon: IconSettings },
  ]

  const currentLabel = navItems.find(item =>
    item.end ? location.pathname === item.to : location.pathname.startsWith(item.to)
  )?.label || t('platform_admin')

  return (
    <div className="platform-layout">
      {/* Mobile topbar */}
      <div className="platform-mobile-topbar">
        <button className="platform-mobile-menu-btn" onClick={() => setSidebarOpen(true)}>
          <IconMenu2 size={20} stroke={1.5} />
        </button>
        <span className="platform-mobile-title">{currentLabel}</span>
        <div style={{ width: 36 }} />
      </div>

      {/* Sidebar overlay for mobile */}
      {sidebarOpen && <div className="platform-sidebar-overlay" onClick={() => setSidebarOpen(false)} />}

      <aside className={`platform-sidebar ${sidebarOpen ? 'open' : ''}`}>
        <div className="platform-sidebar-header">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flex: 1 }}>
            <IconShieldLock size={18} stroke={1.5} style={{ color: 'var(--primary)' }} />
            <div>
              <div style={{ fontSize: 13, fontWeight: 700, color: 'var(--text-heading)', letterSpacing: '-0.01em' }}>
                {t('platform_admin')}
              </div>
              <div style={{ fontSize: 11, color: 'var(--text-light)', marginTop: 1 }}>
                {t('platform_admin_desc')}
              </div>
            </div>
          </div>
          <button className="platform-sidebar-close" onClick={() => setSidebarOpen(false)}>
            <IconX size={18} stroke={1.5} />
          </button>
        </div>
        <nav className="platform-nav">
          {navItems.map(item => {
            const Icon = item.icon
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) => `platform-nav-item ${isActive ? 'active' : ''}`}
                onClick={() => setSidebarOpen(false)}
              >
                <Icon size={16} stroke={1.5} />
                <span>{item.label}</span>
              </NavLink>
            )
          })}
        </nav>
        <div className="platform-sidebar-footer">
          <button
            className="platform-back-btn"
            onClick={() => navigate('/ai')}
          >
            <IconArrowLeft size={14} stroke={1.5} />
            {t('back_to_workspace')}
          </button>
          <div style={{ display: 'flex', gap: 6, marginTop: 8 }}>
            <button className="platform-toggle-btn" onClick={toggleTheme} title="Toggle theme">
              {theme === 'dark' ? <IconSun size={14} stroke={1.5} /> : <IconMoon size={14} stroke={1.5} />}
            </button>
            <button className="platform-toggle-btn" onClick={toggleLocale} title="Toggle language">
              <IconLanguage size={14} stroke={1.5} />
              <span style={{ fontSize: 11, marginLeft: 2 }}>{locale === 'en' ? 'VI' : 'EN'}</span>
            </button>
          </div>
        </div>
      </aside>
      <main className="platform-main">
        <Outlet />
      </main>
    </div>
  )
}
