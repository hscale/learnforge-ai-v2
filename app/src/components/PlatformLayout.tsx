import { NavLink, Outlet, useNavigate } from 'react-router-dom'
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
} from '@tabler/icons-react'

export default function PlatformLayout() {
  const { t } = useLocale()
  const { theme, toggleTheme } = useTheme()
  const { toggleLocale, locale } = useLocale()
  const navigate = useNavigate()

  const navItems = [
    { to: '/platform', label: t('platform_dashboard'), icon: IconLayoutDashboard, end: true },
    { to: '/platform/workspaces', label: t('workspaces'), icon: IconBuilding },
    { to: '/platform/users', label: t('users'), icon: IconUsers },
    { to: '/platform/settings', label: t('platform_settings'), icon: IconSettings },
  ]

  return (
    <div className="platform-layout">
      <aside className="platform-sidebar">
        <div className="platform-sidebar-header">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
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
            onClick={() => navigate('/dashboard')}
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
