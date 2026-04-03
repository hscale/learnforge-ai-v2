import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'

type Theme = 'light' | 'dark'
export type ThemePreference = 'light' | 'dark' | 'system'

interface ThemeContextValue {
  theme: Theme
  preference: ThemePreference
  setTheme: (theme: Theme) => void
  setPreference: (pref: ThemePreference) => void
  toggleTheme: () => void
}

const ThemeContext = createContext<ThemeContextValue>({
  theme: 'light',
  preference: 'light',
  setTheme: () => {},
  setPreference: () => {},
  toggleTheme: () => {},
})

function resolveSystemTheme(): Theme {
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

function deriveTheme(pref: ThemePreference): Theme {
  if (pref === 'system') return resolveSystemTheme()
  return pref
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [preference, setPreferenceState] = useState<ThemePreference>(() => {
    const stored = localStorage.getItem('bpms_theme_preference')
    if (stored === 'dark' || stored === 'light' || stored === 'system') return stored
    // Migrate from old key
    const old = localStorage.getItem('bpms_theme')
    if (old === 'dark') return 'dark'
    return 'light'
  })

  const [theme, setThemeState] = useState<Theme>(() => deriveTheme(
    (() => {
      const stored = localStorage.getItem('bpms_theme_preference')
      if (stored === 'dark' || stored === 'light' || stored === 'system') return stored
      const old = localStorage.getItem('bpms_theme')
      if (old === 'dark') return 'dark' as ThemePreference
      return 'light' as ThemePreference
    })()
  ))

  useEffect(() => {
    document.documentElement.dataset.theme = theme
  }, [theme])

  // Listen for system theme changes when preference is 'system'
  useEffect(() => {
    if (preference !== 'system') return
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const handler = () => {
      setThemeState(resolveSystemTheme())
    }
    mq.addEventListener('change', handler)
    return () => mq.removeEventListener('change', handler)
  }, [preference])

  const setPreference = useCallback((pref: ThemePreference) => {
    setPreferenceState(pref)
    localStorage.setItem('bpms_theme_preference', pref)
    // Also update old key for backward compat
    const effective = pref === 'system' ? resolveSystemTheme() : pref
    localStorage.setItem('bpms_theme', effective)
    setThemeState(effective)
  }, [])

  const setTheme = useCallback((newTheme: Theme) => {
    setPreference(newTheme)
  }, [setPreference])

  const toggleTheme = useCallback(() => {
    const cycle: ThemePreference[] = ['light', 'dark', 'system']
    const idx = cycle.indexOf(preference)
    const next = cycle[(idx + 1) % cycle.length]
    setPreference(next)
  }, [preference, setPreference])

  return (
    <ThemeContext.Provider value={{ theme, preference, setTheme, setPreference, toggleTheme }}>
      {children}
    </ThemeContext.Provider>
  )
}

export function useTheme() {
  return useContext(ThemeContext)
}
