import { useState, useEffect, useCallback, useRef } from 'react'
import { useLocale } from '../hooks/useLocale'

interface Language {
  id: string
  code: string
  label: string
  nativeLabel: string | null
  direction: string
  isDefault: boolean
  isActive: boolean
}

interface Voice {
  id: string
  name: string
  gender: string
  language: string
}

// Sample sentences for voice preview
const SAMPLE_TEXT: Record<string, string> = {
  en: 'Hello, I am your AI assistant. How can I help you today?',
  vi: 'Xin chào, tôi là trợ lý AI của bạn. Hôm nay bạn cần gì?',
  ja: 'こんにちは、私はAIアシスタントです。今日は何をお手伝いしましょうか？',
  ko: '안녕하세요, 저는 AI 어시스턴트입니다. 오늘 무엇을 도와드릴까요?',
  zh: '你好，我是你的AI助手。今天我能帮你什么？',
  fr: 'Bonjour, je suis votre assistant IA. Comment puis-je vous aider ?',
  de: 'Hallo, ich bin Ihr KI-Assistent. Wie kann ich Ihnen helfen?',
  es: 'Hola, soy tu asistente de IA. ¿En qué puedo ayudarte hoy?',
  pt: 'Olá, sou seu assistente de IA. Como posso ajudá-lo hoje?',
  th: 'สวัสดี ฉันเป็นผู้ช่วย AI ของคุณ วันนี้ให้ฉันช่วยอะไร?',
  id: 'Halo, saya asisten AI Anda. Apa yang bisa saya bantu hari ini?',
  ms: 'Halo, saya pembantu AI anda. Apa yang boleh saya bantu hari ini?',
}

// Map language code → BCP-47 prefixes used in voice IDs
// e.g. "vi" → ["vi-VN"], "en" → ["en-US", "en-GB"], "zh" → ["cmn-CN", "cmn-TW", "zh-CN", "zh-TW"]
function langCodeToPrefixes(code: string): string[] {
  const map: Record<string, string[]> = {
    en: ['en-US', 'en-GB'],
    vi: ['vi-VN'],
    ja: ['ja-JP'],
    ko: ['ko-KR'],
    zh: ['cmn-CN', 'cmn-TW', 'zh-CN', 'zh-TW'],
    fr: ['fr-FR'],
    de: ['de-DE'],
    es: ['es-ES'],
    pt: ['pt-BR', 'pt-PT'],
    th: ['th-TH'],
    id: ['id-ID'],
    ms: ['ms-MY'],
  }
  return map[code] || [`${code}-`]
}

function getVoiceSettings(): Record<string, string> {
  try {
    return JSON.parse(localStorage.getItem('bpms_tts_voices') || '{}')
  } catch { return {} }
}

function saveVoiceSettings(settings: Record<string, string>) {
  localStorage.setItem('bpms_tts_voices', JSON.stringify(settings))
}

// Friendly label: "vi-VN-Neural2-A" → "Neural2-A"
function voiceLabel(id: string): string {
  const parts = id.split('-')
  // Skip locale prefix (first 2 parts like "vi-VN" or "cmn-CN")
  const rest = parts.slice(2).join('-')
  return rest || id
}

export default function LanguageSettingsPage() {
  const { t } = useLocale()
  const [languages, setLanguages] = useState<Language[]>([])
  const [loading, setLoading] = useState(true)
  const [showAddForm, setShowAddForm] = useState(false)
  const [newLang, setNewLang] = useState({ code: '', label: '', nativeLabel: '', direction: 'ltr', autoTranslate: true })
  const [saving, setSaving] = useState(false)
  const [voiceSettings, setVoiceSettings] = useState<Record<string, string>>(getVoiceSettings)
  const [previewingLang, setPreviewingLang] = useState<string | null>(null)
  const [allVoices, setAllVoices] = useState<Voice[]>([])
  const audioRef = useRef<HTMLAudioElement | null>(null)

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

  const getToken = useCallback(() => {
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return ''
    try { return JSON.parse(tokens).accessToken?.token || '' } catch { return '' }
  }, [])

  const fetchLanguages = useCallback(() => {
    const token = getToken()
    if (!token) return
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ languages { id code label nativeLabel direction isDefault isActive } }' }),
    })
      .then(r => r.json())
      .then(d => {
        setLanguages(d?.data?.languages || [])
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [API_URL, getToken])

  // Fetch available voices from AI provider
  useEffect(() => {
    fetch(`${API_URL}/ai/v1/audio/voices`)
      .then(r => r.json())
      .then(d => {
        if (d?.data) setAllVoices(d.data)
      })
      .catch(() => {})
  }, [API_URL])

  useEffect(() => { fetchLanguages() }, [fetchLanguages])
  useEffect(() => { return () => { audioRef.current?.pause() } }, [])

  const handleAddLanguage = async () => {
    const token = getToken()
    if (!token || !newLang.code || !newLang.label) return
    setSaving(true)
    try {
      await fetch(`${API_URL}/metadata`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({
          query: 'mutation($input: AddLanguageInput!) { addLanguage(input: $input) { id code autoTranslateStatus } }',
          variables: { input: newLang },
        }),
      })
      setShowAddForm(false)
      setNewLang({ code: '', label: '', nativeLabel: '', direction: 'ltr', autoTranslate: true })
      fetchLanguages()
    } catch { /* ignore */ }
    setSaving(false)
  }

  const handleRemove = async (id: string) => {
    if (!confirm('Remove this language and all its translations?')) return
    const token = getToken()
    await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({
        query: 'mutation($id: ID!) { removeLanguage(id: $id) { success deletedTranslationCount } }',
        variables: { id },
      }),
    })
    fetchLanguages()
  }

  const handleSetDefault = async (id: string) => {
    const token = getToken()
    await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({
        query: 'mutation($id: ID!, $input: UpdateLanguageInput!) { updateLanguage(id: $id, input: $input) { id isDefault } }',
        variables: { id, input: { isDefault: true } },
      }),
    })
    fetchLanguages()
  }

  const handleVoiceChange = (langCode: string, voiceId: string) => {
    const updated = { ...voiceSettings, [langCode]: voiceId }
    setVoiceSettings(updated)
    saveVoiceSettings(updated)
  }

  const handlePreview = async (langCode: string) => {
    if (audioRef.current) {
      audioRef.current.pause()
      audioRef.current = null
    }
    if (previewingLang === langCode) {
      setPreviewingLang(null)
      return
    }

    setPreviewingLang(langCode)
    const voice = voiceSettings[langCode] || getDefaultVoice(langCode)
    const sample = SAMPLE_TEXT[langCode] || SAMPLE_TEXT.en

    try {
      const resp = await fetch(`${API_URL}/ai/v1/audio/speech`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ model: 'tts-1', input: sample, voice }),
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

  // Get voices matching a language code
  function getVoicesForLang(code: string): Voice[] {
    const prefixes = langCodeToPrefixes(code)
    return allVoices.filter(v => {
      const vLang = v.language || ''
      return prefixes.some(p => vLang.startsWith(p.split('-')[0]) && vLang === p) ||
             prefixes.some(p => v.id.startsWith(p))
    })
  }

  // First female voice as default, or first voice
  function getDefaultVoice(code: string): string {
    const voices = getVoicesForLang(code)
    const female = voices.find(v => v.gender === 'female')
    return female?.id || voices[0]?.id || 'en-US-Neural2-F'
  }

  return (
    <>
      <div className="settings-page-header">
        <div>
          <h2>{t('languages_title')}</h2>
          <p style={{ color: 'var(--text-light)', margin: '4px 0 0' }}>{t('languages_desc')}</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowAddForm(true)}>{t('add_language')}</button>
      </div>

      {showAddForm && (
        <div className="card" style={{ padding: '16px', marginBottom: '16px' }}>
          <h3 style={{ marginBottom: '12px' }}>{t('add_language_title')}</h3>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: '12px', marginBottom: '12px' }}>
            <div>
              <label className="field-label">{t('language_code')}</label>
              <input className="field-input" value={newLang.code} onChange={e => setNewLang({ ...newLang, code: e.target.value })} placeholder="ja" maxLength={10} />
            </div>
            <div>
              <label className="field-label">{t('language_label')}</label>
              <input className="field-input" value={newLang.label} onChange={e => setNewLang({ ...newLang, label: e.target.value })} placeholder="Japanese" />
            </div>
            <div>
              <label className="field-label">{t('language_native')}</label>
              <input className="field-input" value={newLang.nativeLabel} onChange={e => setNewLang({ ...newLang, nativeLabel: e.target.value })} placeholder="日本語" />
            </div>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '12px', marginBottom: '12px' }}>
            <label style={{ display: 'flex', alignItems: 'center', gap: '6px', cursor: 'pointer' }}>
              <input type="checkbox" checked={newLang.autoTranslate} onChange={e => setNewLang({ ...newLang, autoTranslate: e.target.checked })} />
              {t('auto_translate_label')}
            </label>
            <select className="field-input" value={newLang.direction} onChange={e => setNewLang({ ...newLang, direction: e.target.value })} style={{ width: 'auto' }}>
              <option value="ltr">{t('direction_ltr')}</option>
              <option value="rtl">{t('direction_rtl')}</option>
            </select>
          </div>
          <div style={{ display: 'flex', gap: '8px' }}>
            <button className="btn btn-primary" onClick={handleAddLanguage} disabled={saving || !newLang.code || !newLang.label}>
              {saving ? t('adding') : t('add_language')}
            </button>
            <button className="btn btn-ghost" onClick={() => setShowAddForm(false)}>{t('cancel')}</button>
          </div>
        </div>
      )}

      {loading ? (
        <p>{t('loading')}</p>
      ) : (
        <div className="voice-lang-list">
          {languages.map(lang => {
            const voices = getVoicesForLang(lang.code)
            const selectedVoice = voiceSettings[lang.code] || getDefaultVoice(lang.code)
            return (
              <div key={lang.id} className="voice-lang-card">
                <div className="voice-lang-header">
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                      <span className="voice-lang-name">{lang.nativeLabel || lang.label}</span>
                      <code style={{ fontSize: 11, color: 'var(--text-light)' }}>{lang.code}</code>
                      {lang.isDefault && <span className="tag tag-success" style={{ fontSize: 10 }}>{t('default')}</span>}
                    </div>
                  </div>
                  <div style={{ display: 'flex', gap: '4px', alignItems: 'center' }}>
                    {voices.length > 0 && (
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
                    )}
                    {!lang.isDefault && (
                      <>
                        <button className="btn btn-ghost btn-sm" onClick={() => handleSetDefault(lang.id)}>{t('set_default')}</button>
                        <button className="btn btn-ghost btn-sm btn-danger" onClick={() => handleRemove(lang.id)}>{t('remove')}</button>
                      </>
                    )}
                  </div>
                </div>
                {voices.length > 0 ? (
                  <div className="voice-options">
                    {voices.map(v => (
                      <button
                        key={v.id}
                        className={`voice-chip${selectedVoice === v.id ? ' active' : ''}`}
                        onClick={() => handleVoiceChange(lang.code, v.id)}
                      >
                        <span className={`voice-gender-dot ${v.gender}`} />
                        {voiceLabel(v.id)}
                      </button>
                    ))}
                  </div>
                ) : (
                  <div style={{ fontSize: 12, color: 'var(--text-light)', padding: '4px 0' }}>
                    No voices available for this language
                  </div>
                )}
              </div>
            )
          })}
        </div>
      )}
    </>
  )
}
