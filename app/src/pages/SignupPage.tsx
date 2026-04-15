import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { useLocale } from '../hooks/useLocale'
import TascoLogo from '../components/TascoLogo'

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
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', gap: '10px', marginBottom: '24px' }}>
          <TascoLogo height={36} />
          <span style={{ fontSize: '13px', fontWeight: 600, color: 'var(--text-light)', letterSpacing: '1px', textTransform: 'uppercase' }}>LearnForge AI</span>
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
