import { useState, useEffect, useRef, useCallback } from 'react'
import { useLocale } from '../hooks/useLocale'
import { useAuth } from '../hooks/useAuth'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
const GOOGLE_CLIENT_ID = '619333056752-165aessufru120950on7iaqdmkckt83o.apps.googleusercontent.com'

function getToken(): string {
  try {
    const raw = localStorage.getItem('bpms_tokens')
    return raw ? JSON.parse(raw).accessToken?.token || '' : ''
  } catch { return '' }
}

async function gqlFetch(query: string, variables?: Record<string, unknown>) {
  const token = getToken()
  const res = await fetch(`${API_URL}/graphql`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    body: JSON.stringify({ query, variables }),
  })
  return res.json()
}

export default function SettingsAccountPage() {
  const { t } = useLocale()
  const { user } = useAuth()

  // Profile state
  const [firstName, setFirstName] = useState('')
  const [lastName, setLastName] = useState('')
  const [email, setEmail] = useState('')
  const [profileMsg, setProfileMsg] = useState('')
  const [profileError, setProfileError] = useState('')
  const [profileSaving, setProfileSaving] = useState(false)

  // Password state
  const [currentPassword, setCurrentPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [pwMsg, setPwMsg] = useState('')
  const [pwError, setPwError] = useState('')
  const [pwSaving, setPwSaving] = useState(false)

  // Google link state
  const [googleLinked, setGoogleLinked] = useState(false)
  const [googleMsg, setGoogleMsg] = useState('')
  const [googleError, setGoogleError] = useState('')
  const googleBtnRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (user) {
      setFirstName(user.firstName || '')
      setLastName(user.lastName || '')
      setEmail(user.email || '')
    }
  }, [user])

  // Fetch google link status
  useEffect(() => {
    gqlFetch('{ currentUser { id googleSub } }').then(res => {
      const sub = res?.data?.currentUser?.googleSub
      if (sub) setGoogleLinked(true)
    }).catch(() => {})
  }, [])

  const handleGoogleCredential = useCallback(async (response: { credential: string }) => {
    setGoogleError('')
    setGoogleMsg('')
    try {
      const res = await gqlFetch(
        'mutation($idToken: String!) { linkGoogleAccount(idToken: $idToken) { success } }',
        { idToken: response.credential },
      )
      if (res?.errors) {
        setGoogleError(res.errors[0]?.message || 'Failed')
      } else {
        setGoogleLinked(true)
        setGoogleMsg(t('google_connected'))
      }
    } catch {
      setGoogleError('Failed to link Google account')
    }
  }, [t])

  // Load Google GSI
  useEffect(() => {
    if (googleLinked) return

    const initGoogle = () => {
      if (!window.google || !googleBtnRef.current) return
      window.google.accounts.id.initialize({
        client_id: GOOGLE_CLIENT_ID,
        callback: handleGoogleCredential,
      })
      window.google.accounts.id.renderButton(googleBtnRef.current, {
        theme: 'outline',
        size: 'large',
        text: 'signin_with',
      })
    }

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
  }, [googleLinked, handleGoogleCredential])

  const handleProfileSave = async () => {
    setProfileMsg('')
    setProfileError('')
    setProfileSaving(true)
    try {
      const res = await gqlFetch(
        'mutation($input: UpdateProfileInput!) { updateProfile(input: $input) { id firstName lastName } }',
        { input: { firstName, lastName } },
      )
      if (res?.errors) {
        setProfileError(res.errors[0]?.message || t('save_failed'))
      } else {
        setProfileMsg(t('profile_saved'))
        setTimeout(() => setProfileMsg(''), 3000)
      }
    } catch {
      setProfileError(t('save_failed'))
    } finally {
      setProfileSaving(false)
    }
  }

  const handlePasswordSave = async () => {
    setPwMsg('')
    setPwError('')

    if (newPassword.length < 8) {
      setPwError(t('min_8_chars'))
      return
    }
    if (newPassword !== confirmPassword) {
      setPwError(t('password_mismatch'))
      return
    }

    setPwSaving(true)
    try {
      const res = await gqlFetch(
        'mutation($input: ChangePasswordInput!) { changePassword(input: $input) { success } }',
        { input: { currentPassword: currentPassword || undefined, newPassword } },
      )
      if (res?.errors) {
        setPwError(res.errors[0]?.message || t('save_failed'))
      } else {
        setPwMsg(t('password_changed'))
        setCurrentPassword('')
        setNewPassword('')
        setConfirmPassword('')
        setTimeout(() => setPwMsg(''), 3000)
      }
    } catch {
      setPwError(t('save_failed'))
    } finally {
      setPwSaving(false)
    }
  }

  return (
    <div>
      {/* Profile Section */}
      <div className="settings-section">
        <h2>{t('profile_security_title')}</h2>
        <p>{t('profile_security_desc')}</p>
      </div>

      {profileMsg && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--success-bg)', color: 'var(--success-text)', fontSize: 13 }}>{profileMsg}</div>}
      {profileError && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--error-bg)', color: 'var(--error-text)', fontSize: 13 }}>{profileError}</div>}

      <div className="settings-form" style={{ marginBottom: 32 }}>
        <div className="settings-field">
          <label>{t('first_name_label')}</label>
          <input value={firstName} onChange={e => setFirstName(e.target.value)} />
        </div>
        <div className="settings-field">
          <label>{t('last_name_label')}</label>
          <input value={lastName} onChange={e => setLastName(e.target.value)} />
        </div>
        <div className="settings-field">
          <label>{t('email_label')}</label>
          <input value={email} disabled />
        </div>
        <div className="settings-save-row">
          <button className="btn btn-primary btn-sm" onClick={handleProfileSave} disabled={profileSaving}>
            {profileSaving ? t('saving') : t('save')}
          </button>
        </div>
      </div>

      {/* Password Section */}
      <div className="settings-section">
        <h2>{t('change_password')}</h2>
      </div>

      {pwMsg && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--success-bg)', color: 'var(--success-text)', fontSize: 13 }}>{pwMsg}</div>}
      {pwError && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--error-bg)', color: 'var(--error-text)', fontSize: 13 }}>{pwError}</div>}

      <div className="settings-form" style={{ marginBottom: 32 }}>
        <div className="settings-field">
          <label>{t('current_password')}</label>
          <input type="password" value={currentPassword} onChange={e => setCurrentPassword(e.target.value)} />
        </div>
        <div className="settings-field">
          <label>{t('new_password')}</label>
          <input type="password" value={newPassword} onChange={e => setNewPassword(e.target.value)} />
          {newPassword.length > 0 && newPassword.length < 8 && (
            <div style={{ fontSize: 11, color: 'var(--error-text)', marginTop: 2 }}>{t('min_8_chars')}</div>
          )}
        </div>
        <div className="settings-field">
          <label>{t('confirm_password')}</label>
          <input type="password" value={confirmPassword} onChange={e => setConfirmPassword(e.target.value)} />
          {confirmPassword.length > 0 && newPassword !== confirmPassword && (
            <div style={{ fontSize: 11, color: 'var(--error-text)', marginTop: 2 }}>{t('password_mismatch')}</div>
          )}
        </div>
        <div className="settings-save-row">
          <button className="btn btn-primary btn-sm" onClick={handlePasswordSave} disabled={pwSaving}>
            {pwSaving ? t('saving') : t('save')}
          </button>
        </div>
      </div>

      {/* Connected Accounts Section */}
      <div className="settings-section">
        <h2>{t('connected_accounts')}</h2>
      </div>

      {googleMsg && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--success-bg)', color: 'var(--success-text)', fontSize: 13 }}>{googleMsg}</div>}
      {googleError && <div style={{ padding: '8px 12px', marginBottom: 16, borderRadius: 6, background: 'var(--error-bg)', color: 'var(--error-text)', fontSize: 13 }}>{googleError}</div>}

      <div className="connected-account-row">
        <svg width="20" height="20" viewBox="0 0 24 24">
          <path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 01-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z" fill="#4285F4"/>
          <path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/>
          <path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/>
          <path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/>
        </svg>
        <span style={{ flex: 1, fontSize: 13, color: 'var(--text)' }}>Google</span>
        {googleLinked ? (
          <span style={{ fontSize: 12, color: 'var(--success-text)', fontWeight: 500 }}>{t('google_connected')}</span>
        ) : (
          <div ref={googleBtnRef} />
        )}
      </div>
    </div>
  )
}
