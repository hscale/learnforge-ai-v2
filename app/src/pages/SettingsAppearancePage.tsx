import { useState, useEffect, useRef } from 'react'
import { useLocale } from '../hooks/useLocale'
import { useTheme } from '../hooks/useTheme'
import type { ThemePreference } from '../hooks/useTheme'

// ── Voice config ─────────────────────────────────────────────────
const TTS_VOICES = [
  { id: 'alloy', label: 'Alloy', gender: 'male' },
  { id: 'echo', label: 'Echo', gender: 'male' },
  { id: 'fable', label: 'Fable', gender: 'male' },
  { id: 'onyx', label: 'Onyx', gender: 'male' },
  { id: 'nova', label: 'Nova', gender: 'female' },
  { id: 'shimmer', label: 'Shimmer', gender: 'female' },
  { id: 'coral', label: 'Coral', gender: 'female' },
  { id: 'sage', label: 'Sage', gender: 'female' },
  { id: 'ash', label: 'Ash', gender: 'male' },
  { id: 'ballad', label: 'Ballad', gender: 'female' },
  { id: 'verse', label: 'Verse', gender: 'male' },
]

const VOICE_LANGUAGES = [
  { code: 'en', label: 'English', sample: 'Hello, I am your AI assistant.' },
  { code: 'vi', label: 'Tiếng Việt', sample: 'Xin chào, tôi là trợ lý AI của bạn.' },
  { code: 'ja', label: '日本語', sample: 'こんにちは、私はAIアシスタントです。' },
  { code: 'ko', label: '한국어', sample: '안녕하세요, 저는 AI 어시스턴트입니다.' },
  { code: 'zh', label: '中文', sample: '你好，我是你的AI助手。' },
  { code: 'fr', label: 'Français', sample: 'Bonjour, je suis votre assistant IA.' },
  { code: 'de', label: 'Deutsch', sample: 'Hallo, ich bin Ihr KI-Assistent.' },
  { code: 'es', label: 'Español', sample: 'Hola, soy tu asistente de IA.' },
]

function getVoiceSettings(): Record<string, string> {
  try {
    return JSON.parse(localStorage.getItem('bpms_tts_voices') || '{}')
  } catch { return {} }
}

function saveVoiceSettings(settings: Record<string, string>) {
  localStorage.setItem('bpms_tts_voices', JSON.stringify(settings))
}

export function getVoiceForLocale(locale: string): string {
  const settings = getVoiceSettings()
  return settings[locale] || 'nova'
}

export default function SettingsAppearancePage() {
  const { t } = useLocale()
  const { preference, setPreference } = useTheme()
  const { locale, setLocale } = useLocale()
  const [voiceSettings, setVoiceSettings] = useState<Record<string, string>>(getVoiceSettings)
  const [previewingLang, setPreviewingLang] = useState<string | null>(null)
  const audioRef = useRef<HTMLAudioElement | null>(null)

  // Cleanup audio on unmount
  useEffect(() => {
    return () => { audioRef.current?.pause() }
  }, [])

  const handleVoiceChange = (langCode: string, voiceId: string) => {
    const updated = { ...voiceSettings, [langCode]: voiceId }
    setVoiceSettings(updated)
    saveVoiceSettings(updated)
  }

  const handlePreview = async (langCode: string) => {
    // Stop any playing audio
    if (audioRef.current) {
      audioRef.current.pause()
      audioRef.current = null
    }
    if (previewingLang === langCode) {
      setPreviewingLang(null)
      return
    }

    const lang = VOICE_LANGUAGES.find(l => l.code === langCode)
    if (!lang) return

    setPreviewingLang(langCode)
    const voice = voiceSettings[langCode] || 'nova'
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

    try {
      const resp = await fetch(`${API_URL}/ai/v1/audio/speech`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ model: 'tts-1', input: lang.sample, voice }),
      })
      if (resp.ok && resp.headers.get('content-type')?.includes('audio')) {
        const blob = await resp.blob()
        const url = URL.createObjectURL(blob)
        const audio = new Audio(url)
        audioRef.current = audio
        audio.onended = () => { URL.revokeObjectURL(url); setPreviewingLang(null); audioRef.current = null }
        audio.onerror = () => { URL.revokeObjectURL(url); setPreviewingLang(null); audioRef.current = null }
        audio.play()
      } else {
        setPreviewingLang(null)
      }
    } catch {
      setPreviewingLang(null)
    }
  }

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

      {/* Voice settings per language */}
      <div className="settings-section">
        <h2>{t('voice_settings_title') || 'AI Voice'}</h2>
        <p>{t('voice_settings_desc') || 'Choose a voice for the AI assistant in each language.'}</p>
        <div className="voice-settings-grid">
          {VOICE_LANGUAGES.map(lang => {
            const selectedVoice = voiceSettings[lang.code] || 'nova'
            return (
              <div key={lang.code} className="voice-lang-card">
                <div className="voice-lang-header">
                  <span className="voice-lang-name">{lang.label}</span>
                  <button
                    className={`voice-preview-btn${previewingLang === lang.code ? ' active' : ''}`}
                    onClick={() => handlePreview(lang.code)}
                    title="Preview voice"
                    type="button"
                  >
                    {previewingLang === lang.code ? (
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor" stroke="none">
                        <rect x="6" y="6" width="12" height="12" rx="2" />
                      </svg>
                    ) : (
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor" stroke="none">
                        <polygon points="6 3 20 12 6 21 6 3" />
                      </svg>
                    )}
                  </button>
                </div>
                <div className="voice-options">
                  {TTS_VOICES.map(v => (
                    <button
                      key={v.id}
                      className={`voice-chip${selectedVoice === v.id ? ' active' : ''}`}
                      onClick={() => handleVoiceChange(lang.code, v.id)}
                    >
                      <span className={`voice-gender-dot ${v.gender}`} />
                      {v.label}
                    </button>
                  ))}
                </div>
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
