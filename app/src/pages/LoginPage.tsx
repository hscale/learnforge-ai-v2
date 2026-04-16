import { useState, useEffect, useRef, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { useLocale } from '../hooks/useLocale'
import TascoLogo from '../components/TascoLogo'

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

// QR Code for https://app.isobpms.com — Version 2, 25×25, EC Level L
const QR_ROWS = [
  "1111111001001111001111111",
  "1000001000111111001000001",
  "1011101011101000101011101",
  "1011101001110011101011101",
  "1011101000100001001011101",
  "1000001001000001001000001",
  "1111111010101010101111111",
  "0000000011101110000000000",
  "1110111110110110111000100",
  "1100100100110000101000001",
  "0111011001000100001110111",
  "1010000000010100110100010",
  "1111011110001101111001011",
  "0101110011011100101001001",
  "1001011011111110001100111",
  "0111100010101110010010010",
  "1011101111110100111111000",
  "0000000010110000100011011",
  "1111111010100101101011011",
  "1000001011110110100011001",
  "1011101011001100111111011",
  "1011101001111000010111100",
  "1011101010111000000010001",
  "1000001010101111101011010",
  "1111111011111011100100011",
]

// Total height: QR + padding + brand text
const QR_PADDING = 12
const BRAND_HEIGHT = 28

function QrCode({ size = 160, onSave }: { size?: number; onSave?: () => void }) {
  const canvasSize = size
  const totalHeight = canvasSize + BRAND_HEIGHT
  const n = QR_ROWS.length
  const cellSize = canvasSize / (n + 2)
  const rects: JSX.Element[] = []
  // Center logo clear zone (5x5 cells in middle)
  const centerStart = Math.floor(n / 2) - 2
  const centerEnd = Math.floor(n / 2) + 3
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      // Skip center zone for logo overlay
      if (y >= centerStart && y < centerEnd && x >= centerStart && x < centerEnd) continue
      if (QR_ROWS[y][x] === '1') {
        rects.push(<rect key={`${y}-${x}`} x={(x + 1) * cellSize} y={(y + 1) * cellSize} width={cellSize} height={cellSize} />)
      }
    }
  }
  // Center logo position
  const logoSize = cellSize * 5
  const logoX = (canvasSize - logoSize) / 2
  const logoY = (canvasSize - logoSize) / 2

  const svgId = 'qr-svg-download'

  return (
    <svg id={svgId} width={canvasSize} height={totalHeight} viewBox={`0 0 ${canvasSize} ${totalHeight}`}
      style={{ background: '#fff', borderRadius: 6, cursor: onSave ? 'pointer' : undefined }}
      onClick={onSave}
    >
      {/* QR modules */}
      <g fill="#1a1a1a">{rects}</g>

      {/* Center logo: white bg + book icon */}
      <rect x={logoX - 2} y={logoY - 2} width={logoSize + 4} height={logoSize + 4} rx={4} fill="#fff" />
      <svg x={logoX} y={logoY} width={logoSize} height={logoSize} viewBox="0 0 64 64">
        <rect width="64" height="64" rx="14" fill="#1B2A4A"/>
        <path d="M14 18h14a6 6 0 016 6v22a4.5 4.5 0 00-4.5-4.5H14z" fill="#ffffff" opacity="0.9"/>
        <path d="M50 18H36a6 6 0 00-6 6v22a4.5 4.5 0 014.5-4.5H50z" fill="#1a56db" opacity="0.9"/>
      </svg>

      {/* Brand text below QR */}
      <text x={canvasSize / 2} y={canvasSize + 18} textAnchor="middle" fontFamily="system-ui, sans-serif" fontSize="13" fontWeight="700" fill="#132f5e">
        TASCO <tspan fill="#1a56db">LearnForge</tspan>
      </text>
    </svg>
  )
}

function downloadQr() {
  const svg = document.getElementById('qr-svg-download')
  if (!svg) return
  const svgData = new XMLSerializer().serializeToString(svg)
  const canvas = document.createElement('canvas')
  const scale = 3 // retina quality
  const w = svg.clientWidth * scale
  const h = svg.clientHeight * scale
  canvas.width = w
  canvas.height = h
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const img = new Image()
  img.onload = () => {
    ctx.fillStyle = '#ffffff'
    ctx.fillRect(0, 0, w, h)
    ctx.drawImage(img, 0, 0, w, h)
    const link = document.createElement('a')
    link.download = 'iso-bpms-qr.png'
    link.href = canvas.toDataURL('image/png')
    link.click()
  }
  img.src = 'data:image/svg+xml;base64,' + btoa(unescape(encodeURIComponent(svgData)))
}

export default function LoginPage() {
  const { login, googleLogin } = useAuth()
  const { t } = useLocale()
  const DEMO_EMAIL = 'demo@tasco.vn'
  const DEMO_PASSWORD = 'Tasco2026!'
  const [email, setEmail] = useState(DEMO_EMAIL)
  const [password, setPassword] = useState(DEMO_PASSWORD)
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
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', gap: '10px', marginBottom: '24px' }}>
          <TascoLogo height={36} />
          <span style={{ fontSize: '13px', fontWeight: 600, color: 'var(--text-light)', letterSpacing: '1px', textTransform: 'uppercase' }}>LearnForge AI</span>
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
        <div className="demo-credentials">
          <div className="demo-credentials-title">Demo Credentials</div>
          <div className="demo-credentials-row">
            <span className="demo-credentials-label">Email:</span>
            <code className="demo-credentials-value">{DEMO_EMAIL}</code>
          </div>
          <div className="demo-credentials-row">
            <span className="demo-credentials-label">Password:</span>
            <code className="demo-credentials-value">{DEMO_PASSWORD}</code>
          </div>
          <div className="demo-credentials-row">
            <span className="demo-credentials-label">URL:</span>
            <code className="demo-credentials-value">learnforge.isobpms.com</code>
          </div>
        </div>

        <p className="auth-footer">
          {t('no_account')} <Link to="/signup">{t('sign_up')}</Link>
        </p>

        <div className="auth-qr">
          <QrCode size={140} />
          <div className="auth-qr-actions">
            <span className="auth-qr-label">Scan to open on mobile</span>
            <button type="button" className="auth-qr-save" onClick={downloadQr}>
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
                <polyline points="7 10 12 15 17 10" />
                <line x1="12" y1="15" x2="12" y2="3" />
              </svg>
              Save
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
