import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { useLocale } from '../hooks/useLocale'

export default function SignupPage() {
  const { signup } = useAuth()
  const { t } = useLocale()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [firstName, setFirstName] = useState('')
  const [lastName, setLastName] = useState('')
  const [wsName, setWsName] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await signup(email, password, wsName, firstName, lastName)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Signup failed'
      setError(msg)
    } finally {
      setLoading(false)
    }
  }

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
        <h1>{t('create_account')}</h1>
        <p className="auth-subtitle">{t('get_started')}</p>
        {error && <div className="error-msg">{error}</div>}
        <form onSubmit={handleSubmit}>
          <div className="form-row">
            <label>
              {t('first_name')}
              <input
                type="text"
                value={firstName}
                onChange={e => setFirstName(e.target.value)}
                required
                placeholder={t('first_name_placeholder')}
              />
            </label>
            <label>
              {t('last_name')}
              <input
                type="text"
                value={lastName}
                onChange={e => setLastName(e.target.value)}
                required
                placeholder={t('last_name_placeholder')}
              />
            </label>
          </div>
          <label>
            {t('email')}
            <input
              type="email"
              value={email}
              onChange={e => setEmail(e.target.value)}
              required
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
              minLength={8}
              placeholder={t('password_min_chars')}
            />
          </label>
          <label>
            {t('workspace_name')}
            <input
              type="text"
              value={wsName}
              onChange={e => setWsName(e.target.value)}
              required
              placeholder={t('workspace_name_placeholder')}
            />
          </label>
          <button type="submit" className="btn btn-primary btn-full" disabled={loading}>
            {loading ? t('creating_account') : t('create_account')}
          </button>
        </form>
        <p className="auth-footer">
          {t('have_account')} <Link to="/login">{t('sign_in')}</Link>
        </p>
      </div>
    </div>
  )
}
