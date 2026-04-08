import { useAuth } from '../hooks/useAuth'
import { useLocale } from '../hooks/useLocale'

export default function AIGreeting() {
  const { user } = useAuth()
  const { t } = useLocale()

  const hour = new Date().getHours()
  const greetingKey = hour < 12 ? 'ai_greeting_morning' : hour < 18 ? 'ai_greeting_afternoon' : 'ai_greeting_evening'
  const firstName = user?.firstName || ''

  return (
    <div className="ai-greeting">
      <div className="ai-greeting-icon">
        <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round">
          <rect x="3" y="4" width="18" height="12" rx="3" />
          <circle cx="9" cy="10" r="1.5" fill="currentColor" stroke="none" />
          <circle cx="15" cy="10" r="1.5" fill="currentColor" stroke="none" />
          <path d="M9 20l3-4 3 4" />
        </svg>
      </div>
      <h1 className="ai-greeting-text">
        {t(greetingKey)}{firstName ? `, ${firstName}` : ''}
      </h1>
      <p className="ai-greeting-subtitle">{t('ai_greeting_subtitle')}</p>
    </div>
  )
}
