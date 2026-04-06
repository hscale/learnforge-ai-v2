import { useState, useEffect, useRef, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { useLocale } from '../hooks/useLocale'

const GOOGLE_CLIENT_ID = '619333056752-165aessufru120950on7iaqdmkckt83o.apps.googleusercontent.com'

declare global {
  interface Window {
    google?: {
      accounts: {
        id: {
          initialize: (config: Record<string, unknown>) => void
          renderButton: (el: HTMLElement, config: Record<string, unknown>) => void
        }
      }
    }
  }
}

export default function LoginPage() {
  const { login, googleLogin } = useAuth()
  const { t } = useLocale()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const googleBtnRef = useRef<HTMLDivElement>(null)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await login(email, password)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Login failed'
      setError(msg)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const handleCredentialResponse = async (response: { credential: string }) => {
      setError('')
      setLoading(true)
      try {
        await googleLogin(response.credential)
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : 'Google login failed'
        setError(msg)
      } finally {
        setLoading(false)
      }
    }

    const initGoogle = () => {
      if (!window.google || !googleBtnRef.current) return
      window.google.accounts.id.initialize({
        client_id: GOOGLE_CLIENT_ID,
        callback: handleCredentialResponse,
        // FedCM uses browser-native credential picker (no popup/redirect)
        // Works on Chrome 108+ (Android & desktop), Safari 16.4+
        use_fedcm_for_prompt: true,
        itp_support: true,
      })
      window.google.accounts.id.renderButton(googleBtnRef.current, {
        theme: 'outline',
        size: 'large',
        width: '100%',
        text: 'signin_with',
      })
    }

    // Load GSI script if not already loaded
    if (window.google) {
      initGoogle()
    } else {
      const script = document.createElement('script')
      script.src = 'https://accounts.google.com/gsi/client'
      script.async = true
      script.defer = true
      script.onload = initGoogle
      document.head.appendChild(script)
    }
  }, [googleLogin])

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', gap: '10px', marginBottom: '24px' }}>
          <svg width="36" height="36" viewBox="0 0 64 64">
            <circle cx="32" cy="32" r="30" fill="#132f5e"/>
            <rect x="12" y="24" width="12" height="12" rx="2" fill="#ffffff"/>
            <rect x="28" y="14" width="12" height="12" rx="2" fill="#7bc03b"/>
            <rect x="28" y="34" width="12" height="12" rx="2" fill="#ffffff" opacity="0.6"/>
            <rect x="44" y="24" width="12" height="12" rx="2" fill="#7bc03b"/>
            <line x1="24" y1="30" x2="28" y2="20" stroke="#ffffff" strokeWidth="1.5" strokeLinecap="round"/>
            <line x1="24" y1="30" x2="28" y2="40" stroke="#ffffff" strokeWidth="1.5" strokeLinecap="round" opacity="0.6"/>
            <line x1="40" y1="20" x2="44" y2="30" stroke="#7bc03b" strokeWidth="1.5" strokeLinecap="round"/>
            <line x1="40" y1="40" x2="44" y2="30" stroke="#7bc03b" strokeWidth="1.5" strokeLinecap="round" opacity="0.6"/>
          </svg>
          <span style={{ fontSize: '22px', fontWeight: 700, color: 'var(--text-heading)', letterSpacing: '-0.5px' }}>
            ISO <span style={{ color: '#7bc03b' }}>BPMS</span>
          </span>
        </div>
        <h1>{t('sign_in')}</h1>
        <p className="auth-subtitle">{t('welcome_back')}</p>
        {error && <div className="error-msg">{error}</div>}

        <div ref={googleBtnRef} style={{ display: 'flex', justifyContent: 'center', marginBottom: 16 }} />

        <div className="auth-divider">
          <span>{t('or')}</span>
        </div>

        <form onSubmit={handleSubmit}>
          <label>
            {t('email')}
            <input
              type="email"
              value={email}
              onChange={e => setEmail(e.target.value)}
              required
              autoFocus
              placeholder={t('email_placeholder')}
            />
          </label>
          <label>
            {t('password')}
            <input
              type="password"
              value={password}
              onChange={e => setPassword(e.target.value)}
              required
              placeholder={t('password_placeholder')}
            />
          </label>
          <button type="submit" className="btn btn-primary btn-full" disabled={loading}>
            {loading ? t('signing_in') : t('sign_in')}
          </button>
        </form>
        <p className="auth-footer">
          {t('no_account')} <Link to="/signup">{t('sign_up')}</Link>
        </p>
      </div>
    </div>
  )
}
