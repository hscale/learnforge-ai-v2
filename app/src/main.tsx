import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { ApolloProvider } from '@apollo/client/react'
import { client } from './graphql/client'
import { AuthProvider } from './hooks/useAuth'
import { ThemeProvider } from './hooks/useTheme'
import { LocaleProvider } from './hooks/useLocale'
import { ToastProvider } from './components/Toast'
import App from './App'
import './index.css'

// Auto-detect new builds and reload
;(function checkBuildVersion() {
  let currentVersion: string | null = null
  const CHECK_INTERVAL = 60_000 // every 60s

  async function check() {
    try {
      const res = await fetch('/build-version.json', { cache: 'no-store' })
      if (!res.ok) return
      const { version } = await res.json()
      if (currentVersion === null) {
        currentVersion = version
      } else if (version !== currentVersion) {
        // New build detected — reload on next navigation or after idle
        console.log('[LearnForge] New build detected, reloading...')
        window.location.reload()
      }
    } catch { /* ignore fetch errors */ }
  }

  // Check on visibility change (tab refocus) + periodic
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') check()
  })
  setInterval(check, CHECK_INTERVAL)
  check()
})()

createRoot(document.getElementById('root')!).render(
  <ApolloProvider client={client}>
    <ThemeProvider>
      <LocaleProvider>
        <BrowserRouter>
          <AuthProvider>
            <ToastProvider>
              <App />
            </ToastProvider>
          </AuthProvider>
        </BrowserRouter>
      </LocaleProvider>
    </ThemeProvider>
  </ApolloProvider>
)
