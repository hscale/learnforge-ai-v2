import { useLocale } from '../hooks/useLocale'
import { useTheme } from '../hooks/useTheme'
import type { ThemePreference } from '../hooks/useTheme'

export default function SettingsAppearancePage() {
  const { t } = useLocale()
  const { theme, preference, setPreference } = useTheme()
  const { locale, setLocale } = useLocale()

  const themes: { value: ThemePreference; label: string; desc?: string }[] = [
    { value: 'light', label: t('theme_light') },
    { value: 'dark', label: t('theme_dark') },
    { value: 'system', label: t('theme_system'), desc: t('theme_auto_desc') },
  ]

  const languages = [
    { value: 'en' as const, label: 'English', flag: 'EN' },
    { value: 'vi' as const, label: 'Tieng Viet', flag: 'VI' },
  ]

  return (
    <div>
      <div className="settings-section">
        <h2>{t('appearance_title')}</h2>
        <p>{t('appearance_desc')}</p>
      </div>

      {/* Theme cards */}
      <div className="settings-section">
        <div className="theme-card-group">
          {themes.map(th => (
            <div
              key={th.value}
              className={`theme-card${preference === th.value ? ' active' : ''}`}
              onClick={() => setPreference(th.value)}
            >
              <div style={{
                width: 80,
                height: 48,
                borderRadius: 4,
                margin: '0 auto 8px',
                border: '1px solid var(--border)',
                overflow: 'hidden',
                display: 'flex',
              }}>
                {th.value === 'light' && (
                  <div style={{ width: '100%', height: '100%', background: '#ffffff' }} />
                )}
                {th.value === 'dark' && (
                  <div style={{ width: '100%', height: '100%', background: '#1a1a2e' }} />
                )}
                {th.value === 'system' && (
                  <>
                    <div style={{ width: '50%', height: '100%', background: '#ffffff' }} />
                    <div style={{ width: '50%', height: '100%', background: '#1a1a2e' }} />
                  </>
                )}
              </div>
              <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--text)' }}>{th.label}</div>
              {th.desc && <div style={{ fontSize: 11, color: 'var(--text-light)', marginTop: 2 }}>{th.desc}</div>}
            </div>
          ))}
        </div>
      </div>

      {/* Language cards */}
      <div className="settings-section">
        <h2>{t('language_title')}</h2>
        <p>{t('language_desc')}</p>
        <div className="locale-card-group">
          {languages.map(lang => (
            <div
              key={lang.value}
              className={`locale-card${locale === lang.value ? ' active' : ''}`}
              onClick={() => setLocale(lang.value)}
            >
              <div style={{ fontSize: 20, marginBottom: 4 }}>{lang.flag}</div>
              <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--text)' }}>{lang.label}</div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
