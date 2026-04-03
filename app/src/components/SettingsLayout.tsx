import { NavLink, Outlet } from 'react-router-dom'
import { IconUser, IconSettings, IconDatabase, IconUsers, IconWebhook, IconPackages, IconFileText } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

const SETTINGS_NAV = [
  { labelKey: 'profile', path: '/settings/profile', icon: IconUser },
  { labelKey: 'general', path: '/settings/general', icon: IconSettings },
  { labelKey: 'data_model', path: '/settings/data-model', icon: IconDatabase },
  { labelKey: 'members', path: '/settings/members', icon: IconUsers },
  { labelKey: 'modules_title', path: '/settings/modules', icon: IconPackages },
  { labelKey: 'apis_webhooks', path: '/settings/apis', icon: IconWebhook },
  { labelKey: 'audit_log', path: '/settings/audit-log', icon: IconFileText },
]

export default function SettingsLayout() {
  const { t } = useLocale()

  return (
    <div className="settings-layout">
      <aside className="settings-sidebar">
        <div style={{ fontSize: 11, fontWeight: 500, textTransform: 'uppercase', letterSpacing: 0.5, color: 'var(--text-light)', padding: '16px 16px 8px' }}>
          {t('settings')}
        </div>
        {SETTINGS_NAV.map(item => (
          <NavLink
            key={item.path}
            to={item.path}
            className={({ isActive }) => `settings-sidebar-item${isActive ? ' active' : ''}`}
          >
            <item.icon size={15} stroke={1.5} />
            {t(item.labelKey)}
          </NavLink>
        ))}
      </aside>
      <div className="settings-content">
        <Outlet />
      </div>
    </div>
  )
}
