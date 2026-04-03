import { useState, useEffect, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import { IconBell, IconCheck, IconAlertTriangle, IconCheckbox, IconBolt } from '@tabler/icons-react'
import { useNotifications } from '../hooks/useNotifications'
import { useLocale } from '../hooks/useLocale'

const TYPE_ICONS: Record<string, typeof IconBell> = {
  task_assigned: IconCheckbox,
  approval_requested: IconCheck,
  workflow_completed: IconBolt,
  workflow_failed: IconAlertTriangle,
  sla_breach: IconAlertTriangle,
}

export default function NotificationBell() {
  const { t } = useLocale()
  const navigate = useNavigate()
  const { unread, notifications, loading, markRead, markAllRead, refetch } = useNotifications()
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)

  // Close on outside click
  useEffect(() => {
    if (!open) return
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [open])

  // Refetch when opening
  useEffect(() => {
    if (open) refetch()
  }, [open, refetch])

  const handleClick = (notif: { id: string; link: string; isRead: boolean }) => {
    if (!notif.isRead) markRead(notif.id)
    if (notif.link) navigate(notif.link)
    setOpen(false)
  }

  return (
    <div className="notification-bell" ref={ref}>
      <button
        onClick={() => setOpen(!open)}
        className="btn btn-ghost"
        style={{ padding: '4px 6px', position: 'relative' }}
        aria-label={t('notifications')}
      >
        <IconBell size={18} stroke={1.5} />
        {unread > 0 && (
          <span className="notification-badge">{unread > 99 ? '99+' : unread}</span>
        )}
      </button>

      {open && (
        <div className="notification-dropdown">
          <div style={{
            display: 'flex', alignItems: 'center', justifyContent: 'space-between',
            padding: '12px 16px', borderBottom: '1px solid var(--border)',
          }}>
            <span style={{ fontWeight: 600, fontSize: 14, color: 'var(--text-heading)' }}>
              {t('notifications')}
            </span>
            {unread > 0 && (
              <button
                onClick={() => markAllRead()}
                className="btn btn-ghost btn-sm"
                style={{ fontSize: 11, padding: '2px 6px' }}
              >
                {t('mark_all_read')}
              </button>
            )}
          </div>

          {loading ? (
            <div style={{ padding: 24, textAlign: 'center', color: 'var(--text-light)', fontSize: 13 }}>
              {t('loading')}
            </div>
          ) : notifications.length === 0 ? (
            <div style={{ padding: 32, textAlign: 'center', color: 'var(--text-light)', fontSize: 13 }}>
              {t('no_notifications')}
            </div>
          ) : (
            notifications.map((notif) => {
              const Icon = TYPE_ICONS[notif.type] || IconBell
              return (
                <div
                  key={notif.id}
                  className={`notification-item${notif.isRead ? '' : ' notification-item--unread'}`}
                  onClick={() => handleClick(notif)}
                >
                  <Icon size={16} stroke={1.5} style={{ flexShrink: 0, marginTop: 2, color: 'var(--text-light)' }} />
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div className="notification-title">{notif.title}</div>
                    {notif.body && (
                      <div style={{ fontSize: 12, color: 'var(--text-light)', marginTop: 2, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {notif.body}
                      </div>
                    )}
                    <div className="notification-time">{formatRelativeTime(notif.createdAt)}</div>
                  </div>
                  {!notif.isRead && (
                    <span style={{
                      width: 8, height: 8, borderRadius: '50%', background: 'var(--accent)', flexShrink: 0, marginTop: 4,
                    }} />
                  )}
                </div>
              )
            })
          )}

          <div className="notification-footer">
            <button
              onClick={() => { setOpen(false) }}
              className="btn btn-ghost btn-sm"
              style={{ fontSize: 12 }}
            >
              {t('view_all')}
            </button>
          </div>
        </div>
      )}
    </div>
  )
}

function formatRelativeTime(dateStr: string): string {
  const diff = Date.now() - new Date(dateStr).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return 'just now'
  if (mins < 60) return `${mins}m ago`
  const hrs = Math.floor(mins / 60)
  if (hrs < 24) return `${hrs}h ago`
  const days = Math.floor(hrs / 24)
  return `${days}d ago`
}
