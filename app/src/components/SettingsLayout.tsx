import { useState } from 'react'
import { NavLink, Outlet, useLocation } from 'react-router-dom'
import { IconShieldLock, IconPalette, IconSettings, IconUsers, IconPackages, IconDatabase, IconWebhook, IconBuildingSkyscraper, IconFileText, IconLanguage, IconAbc, IconLock, IconLayoutList, IconPlugConnected, IconChevronDown, IconX, IconMail } from '@tabler/icons-react'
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
      { labelKey: 'email_accounts_title', path: '/settings/email-accounts', icon: IconMail },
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

const ALL_ITEMS = SETTINGS_SECTIONS.flatMap(s => s.items)

export default function SettingsLayout() {
  const { t } = useLocale()
  const location = useLocation()
  const [mobileNavOpen, setMobileNavOpen] = useState(false)

  const currentItem = ALL_ITEMS.find(item => location.pathname === item.path) || ALL_ITEMS[0]
  const CurrentIcon = currentItem.icon

  return (
    <div className="settings-layout">
      {/* Mobile nav selector */}
      <div className="settings-mobile-nav">
        <button
          className="settings-mobile-nav-btn"
          onClick={() => setMobileNavOpen(!mobileNavOpen)}
        >
          <CurrentIcon size={16} stroke={1.5} />
          <span>{t(currentItem.labelKey)}</span>
          <IconChevronDown size={16} stroke={1.5} style={{ marginLeft: 'auto', transform: mobileNavOpen ? 'rotate(180deg)' : 'none', transition: 'transform 0.2s' }} />
        </button>
        {mobileNavOpen && (
          <div className="settings-mobile-dropdown">
            <div className="settings-mobile-dropdown-header">
              <span>{t('settings')}</span>
              <button className="settings-mobile-dropdown-close" onClick={() => setMobileNavOpen(false)}>
                <IconX size={18} stroke={1.5} />
              </button>
            </div>
            {SETTINGS_SECTIONS.map(section => (
              <div key={section.label}>
                <div className="settings-section-header">{t(section.label)}</div>
                {section.items.map(item => (
                  <NavLink
                    key={item.path}
                    to={item.path}
                    className={({ isActive }) => `settings-sidebar-item${isActive ? ' active' : ''}`}
                    onClick={() => setMobileNavOpen(false)}
                  >
                    <item.icon size={15} stroke={1.5} />
                    {t(item.labelKey)}
                  </NavLink>
                ))}
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Desktop sidebar */}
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
