import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'
import en from '../i18n/en.json'
import vi from '../i18n/vi.json'

// Static translations as fallback until DB translations are loaded
const staticTranslations: Record<string, Record<string, string>> = { en, vi }

interface LanguageInfo {
  code: string
  label: string
  nativeLabel: string | null
  direction: string
  isDefault: boolean
  isActive: boolean
}

interface LocaleContextValue {
  locale: string
  setLocale: (locale: string) => void
  t: (key: string) => string
  languages: LanguageInfo[]
}

const LocaleContext = createContext<LocaleContextValue>({
  locale: 'en',
  setLocale: () => {},
  t: (key: string) => key,
  languages: [],
})

export function LocaleProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<string>(() => {
    return localStorage.getItem('bpms_locale') || 'en'
  })

  const [dbTranslations, setDbTranslations] = useState<Record<string, string>>({})
  const [languages, setLanguages] = useState<LanguageInfo[]>([])

  // Fetch translations from metadata API
  const fetchTranslations = useCallback((langCode: string) => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return }
    if (!token) return

    // Check localStorage cache
    const cacheKey = `bpms_i18n_${langCode}`
    const cached = localStorage.getItem(cacheKey)
    if (cached) {
      try {
        const parsed = JSON.parse(cached)
        if (parsed && typeof parsed === 'object') {
          setDbTranslations(parsed)
        }
      } catch { /* ignore bad cache */ }
    }

    // Fetch fresh from API (use variables, not inline args — metadata handler reads req.Variables)
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({
        query: '{ translationsFlatMap }',
        variables: { langCode },
      }),
    })
      .then(r => r.json())
      .then(d => {
        const flatMap = d?.data?.translationsFlatMap
        if (flatMap && typeof flatMap === 'object') {
          setDbTranslations(flatMap)
          localStorage.setItem(cacheKey, JSON.stringify(flatMap))
        }
      })
      .catch(() => {})
  }, [])

  // Fetch available languages
  useEffect(() => {
    const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return
    let token = ''
    try { token = JSON.parse(tokens).accessToken?.token || '' } catch { return }
    if (!token) return

    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ languages { code label nativeLabel direction isDefault isActive } }' }),
    })
      .then(r => r.json())
      .then(d => {
        const langs = d?.data?.languages
        if (Array.isArray(langs) && langs.length > 0) {
          setLanguages(langs)
        }
      })
      .catch(() => {})
  }, [])

  // Fetch translations when locale changes
  useEffect(() => {
    fetchTranslations(locale)
  }, [locale, fetchTranslations])

  const setLocale = useCallback((newLocale: string) => {
    setLocaleState(newLocale)
    localStorage.setItem('bpms_locale', newLocale)
  }, [])

  // Translation lookup: DB translations → static fallback → English fallback → key
  const t = useCallback((key: string): string => {
    // Check DB translations (namespaced: "namespace.key" format)
    // Try with "core." prefix first (most common namespace)
    if (dbTranslations[`core.${key}`]) return dbTranslations[`core.${key}`]
    // Try exact key (already namespaced)
    if (dbTranslations[key]) return dbTranslations[key]
    // Strip "core." prefix and search across all namespaces (module translations use module namespace)
    const bareKey = key.startsWith('core.') ? key.slice(5) : key
    if (bareKey !== key) {
      // Search all DB translations for any namespace matching this bare key
      for (const [dbKey, dbVal] of Object.entries(dbTranslations)) {
        if (dbKey.endsWith(`.${bareKey}`)) return dbVal
      }
    }
    // Fallback to static JSON translations (try bare key too)
    if (staticTranslations[locale]?.[key]) return staticTranslations[locale][key]
    if (staticTranslations[locale]?.[bareKey]) return staticTranslations[locale][bareKey]
    if (staticTranslations.en?.[key]) return staticTranslations.en[key]
    if (staticTranslations.en?.[bareKey]) return staticTranslations.en[bareKey]
    return key
  }, [locale, dbTranslations])

  return (
    <LocaleContext.Provider value={{ locale, setLocale, t, languages }}>
      {children}
    </LocaleContext.Provider>
  )
}

export function useLocale() {
  return useContext(LocaleContext)
}
