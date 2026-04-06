import { NavLink, Outlet } from 'react-router-dom'
import { IconShieldLock, IconPalette, IconSettings, IconUsers, IconPackages, IconDatabase, IconWebhook, IconBuildingSkyscraper, IconFileText, IconLanguage, IconAbc, IconLock, IconLayoutList, IconPlugConnected } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'

const SETTINGS_SECTIONS = [
  {
    label: 'account_section',
    items: [
      { labelKey: 'profile_security', path: '/settings/profile', icon: IconShieldLock },
      { labelKey: 'appearance', path: '/settings/appearance', icon: IconPalette },
    ],
  },
  {
    label: 'workspace_section',
    items: [
      { labelKey: 'general', path: '/settings/general', icon: IconSettings },
      { labelKey: 'members', path: '/settings/members', icon: IconUsers },
      { labelKey: 'roles_permissions', path: '/settings/roles', icon: IconLock },
      { labelKey: 'modules_title', path: '/settings/modules', icon: IconPackages },
      { labelKey: 'workspaces_title', path: '/settings/workspaces', icon: IconBuildingSkyscraper },
      { labelKey: 'language_title', path: '/settings/languages', icon: IconLanguage },
      { labelKey: 'translations', path: '/settings/translations', icon: IconAbc },
      { labelKey: 'navigation', path: '/settings/navigation', icon: IconLayoutList },
      { labelKey: 'channels_title', path: '/settings/channels', icon: IconPlugConnected },
    ],
  },
  {
    label: 'developer_section',
    items: [
      { labelKey: 'data_model', path: '/settings/data-model', icon: IconDatabase },
      { labelKey: 'apis_webhooks', path: '/settings/apis', icon: IconWebhook },
      { labelKey: 'audit_log', path: '/settings/audit-log', icon: IconFileText },
    ],
  },
]

export default function SettingsLayout() {
  const { t } = useLocale()

  return (
    <div className="settings-layout">
      <aside className="settings-sidebar">
        {SETTINGS_SECTIONS.map(section => (
          <div key={section.label}>
            <div className="settings-section-header">
              {t(section.label)}
            </div>
            {section.items.map(item => (
              <NavLink
                key={item.path}
                to={item.path}
                className={({ isActive }) => `settings-sidebar-item${isActive ? ' active' : ''}`}
              >
                <item.icon size={15} stroke={1.5} />
                {t(item.labelKey)}
              </NavLink>
            ))}
          </div>
        ))}
      </aside>
      <div className="settings-content">
        <Outlet />
      </div>
    </div>
  )
}
