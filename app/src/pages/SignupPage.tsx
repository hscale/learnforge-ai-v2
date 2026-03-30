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
                placeholder="Jane"
              />
            </label>
            <label>
              {t('last_name')}
              <input
                type="text"
                value={lastName}
                onChange={e => setLastName(e.target.value)}
                required
                placeholder="Doe"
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
              placeholder="you@company.com"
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
              placeholder="Min 8 characters"
            />
          </label>
          <label>
            {t('workspace_name')}
            <input
              type="text"
              value={wsName}
              onChange={e => setWsName(e.target.value)}
              required
              placeholder="My Company"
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
