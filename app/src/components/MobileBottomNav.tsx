import { useLocation, useNavigate } from 'react-router-dom'
import { useLocale } from '../hooks/useLocale'
import { useInboxCount } from '../hooks/useInboxCount'

interface Props {
  onMenuToggle: () => void
}

export default function MobileBottomNav({ onMenuToggle }: Props) {
  const { t } = useLocale()
  const location = useLocation()
  const navigate = useNavigate()
  const inboxCounts = useInboxCount()

  const isActive = (path: string) => location.pathname === path || location.pathname.startsWith(path + '/')

  return (
    <nav className="mobile-bottom-nav">
      <button
        className={`mobile-nav-item${isActive('/ai') || location.pathname === '/' ? ' mobile-nav-item--active' : ''}`}
        onClick={() => navigate('/ai')}
      >
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
          <rect x="3" y="4" width="18" height="12" rx="3" />
          <circle cx="9" cy="10" r="1.5" fill="currentColor" stroke="none" />
          <circle cx="15" cy="10" r="1.5" fill="currentColor" stroke="none" />
          <path d="M9 20l3-4 3 4" />
        </svg>
        <span>{t('mobile_nav_chat')}</span>
      </button>

      <button
        className={`mobile-nav-item${isActive('/tasks') ? ' mobile-nav-item--active' : ''}`}
        onClick={() => navigate('/tasks')}
      >
        <div style={{ position: 'relative', display: 'inline-flex' }}>
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="22 12 16 12 14 15 10 15 8 12 2 12" />
            <path d="M5.45 5.11L2 12v6a2 2 0 002 2h16a2 2 0 002-2v-6l-3.45-6.89A2 2 0 0016.76 4H7.24a2 2 0 00-1.79 1.11z" />
          </svg>
          {inboxCounts.total > 0 && (
            <span className="mobile-nav-badge">{inboxCounts.total > 99 ? '99+' : inboxCounts.total}</span>
          )}
        </div>
        <span>{t('mobile_nav_tasks')}</span>
      </button>

      <button
        className="mobile-nav-item"
        onClick={() => window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true }))}
      >
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="11" cy="11" r="8" />
          <line x1="21" y1="21" x2="16.65" y2="16.65" />
        </svg>
        <span>{t('mobile_nav_search')}</span>
      </button>

      <button
        className="mobile-nav-item"
        onClick={onMenuToggle}
      >
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
          <line x1="3" y1="6" x2="21" y2="6" />
          <line x1="3" y1="12" x2="21" y2="12" />
          <line x1="3" y1="18" x2="21" y2="18" />
        </svg>
        <span>{t('mobile_nav_menu')}</span>
      </button>
    </nav>
  )
}
