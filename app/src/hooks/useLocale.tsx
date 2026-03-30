import { createContext, useContext, useState, useCallback, type ReactNode } from 'react'
import en from '../i18n/en.json'
import vi from '../i18n/vi.json'

type Locale = 'en' | 'vi'

const translations: Record<Locale, Record<string, string>> = { en, vi }

interface LocaleContextValue {
  locale: Locale
  setLocale: (locale: Locale) => void
  t: (key: string) => string
}

const LocaleContext = createContext<LocaleContextValue>({
  locale: 'en',
  setLocale: () => {},
  t: (key: string) => key,
})

export function LocaleProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(() => {
    const stored = localStorage.getItem('bpms_locale')
    return (stored === 'vi' ? 'vi' : 'en') as Locale
  })

  const setLocale = useCallback((newLocale: Locale) => {
    setLocaleState(newLocale)
    localStorage.setItem('bpms_locale', newLocale)
  }, [])

  const t = useCallback((key: string): string => {
    return translations[locale]?.[key] ?? translations.en?.[key] ?? key
  }, [locale])

  return (
    <LocaleContext.Provider value={{ locale, setLocale, t }}>
      {children}
    </LocaleContext.Provider>
  )
}

export function useLocale() {
  return useContext(LocaleContext)
}
