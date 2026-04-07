import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useLocale } from '../hooks/useLocale'
import { useTheme } from '../hooks/useTheme'

export default function PlatformLayout() {
  const { t } = useLocale()
  const { theme, toggleTheme } = useTheme()
  const { toggleLocale, locale } = useLocale()
  const navigate = useNavigate()

  const navItems = [
    { to: '/platform', label: t('platform_dashboard'), icon: '📊', end: true },
    { to: '/platform/workspaces', label: t('workspaces'), icon: '🏢' },
    { to: '/platform/users', label: t('users'), icon: '👤' },
    { to: '/platform/settings', label: t('platform_settings'), icon: '⚙️' },
  ]

  return (
    <div className="platform-layout">
      <aside className="platform-sidebar">
        <div className="platform-sidebar-header">
          <div style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-heading)' }}>
            {t('platform_admin')}
          </div>
          <div style={{ fontSize: 11, color: 'var(--text-light)', marginTop: 2 }}>
            {t('platform_admin_desc')}
          </div>
        </div>
        <nav className="platform-nav">
          {navItems.map(item => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              className={({ isActive }) => `platform-nav-item ${isActive ? 'active' : ''}`}
            >
              <span style={{ fontSize: 14 }}>{item.icon}</span>
              <span>{item.label}</span>
            </NavLink>
          ))}
        </nav>
        <div className="platform-sidebar-footer">
          <button
            className="platform-back-btn"
            onClick={() => navigate('/dashboard')}
          >
            ← {t('back_to_workspace')}
          </button>
          <div style={{ display: 'flex', gap: 8, marginTop: 8 }}>
            <button className="platform-toggle-btn" onClick={toggleTheme} title="Toggle theme">
              {theme === 'dark' ? '☀️' : '🌙'}
            </button>
            <button className="platform-toggle-btn" onClick={toggleLocale} title="Toggle language">
              {locale === 'en' ? 'VI' : 'EN'}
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
