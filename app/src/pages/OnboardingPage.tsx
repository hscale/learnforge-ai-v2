import { useState, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'

interface Template {
  key: string
  label: string
  description: string
  icon: string
  modules: string[]
}

export default function OnboardingPage() {
  const navigate = useNavigate()
  const [step, setStep] = useState<'choose' | 'ai' | 'installing' | 'done'>('choose')
  const [templates, setTemplates] = useState<Template[]>([])
  const [selectedTemplate, setSelectedTemplate] = useState<string | null>(null)
  const [aiDescription, setAiDescription] = useState('')
  const [installProgress, setInstallProgress] = useState('')
  const [installedModules, setInstalledModules] = useState<string[]>([])

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

  const getToken = useCallback(() => {
    const tokens = localStorage.getItem('bpms_tokens')
    if (!tokens) return ''
    try { return JSON.parse(tokens).accessToken?.token || '' } catch { return '' }
  }, [])

  // Fetch templates
  useEffect(() => {
    const token = getToken()
    if (!token) return
    fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query: '{ industryTemplates { key label description icon modules } }' }),
    })
      .then(r => r.json())
      .then(d => setTemplates(d?.data?.industryTemplates || []))
      .catch(() => {})
  }, [API_URL, getToken])

  const handleTemplateInstall = async (templateKey: string) => {
    setStep('installing')
    setInstallProgress('Setting up your workspace...')
    const token = getToken()
    try {
      const res = await fetch(`${API_URL}/metadata`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({
          query: 'mutation { installTemplate }',
          variables: { template: templateKey },
        }),
      })
      const data = await res.json()
      const result = data?.data?.installTemplate
      if (result) {
        setInstalledModules(result.installed || [])
        setInstallProgress(result.message || 'Modules installed!')
      }
      setStep('done')
    } catch {
      setInstallProgress('Something went wrong. You can try again from Settings > Modules.')
      setStep('done')
    }
  }

  const handleAiSetup = async () => {
    if (!aiDescription.trim()) return
    setStep('installing')
    setInstallProgress('AI is analyzing your business and setting up modules...')
    const token = getToken()
    try {
      const res = await fetch(`${API_URL}/ai/chat`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({
          message: `Set up my workspace. My business: ${aiDescription}. Install the most relevant builtin modules (CRM, HRM, Project, Finance, Inventory, Document, Helpdesk, Procurement, Marketing) that match my business. Use the installModule tool for each relevant module. Then briefly describe what you set up.`,
        }),
      })
      // Read SSE stream
      const reader = res.body?.getReader()
      const decoder = new TextDecoder()
      let fullText = ''
      const installed: string[] = []
      if (reader) {
        while (true) {
          const { done, value } = await reader.read()
          if (done) break
          const chunk = decoder.decode(value, { stream: true })
          for (const line of chunk.split('\n')) {
            if (!line.startsWith('data: ')) continue
            try {
              const ev = JSON.parse(line.slice(6))
              if (ev.event === 'text_delta' && ev.data?.text) {
                fullText += ev.data.text
                setInstallProgress(fullText.slice(-200))
              }
              if (ev.event === 'tool_result' && ev.data?.success) {
                const toolResult = ev.data.result
                if (toolResult?.success) {
                  installed.push('module')
                }
              }
            } catch { /* ignore */ }
          }
        }
      }
      setInstalledModules(installed)
      setInstallProgress(fullText || 'Workspace setup complete!')
      setStep('done')
    } catch {
      setInstallProgress('Setup encountered an issue. You can continue from Settings > Modules.')
      setStep('done')
    }
  }

  const handleSkip = () => navigate('/dashboard')
  const handleFinish = () => {
    // Clear any i18n cache so translations reload with new modules
    Object.keys(localStorage).filter(k => k.startsWith('bpms_i18n_')).forEach(k => localStorage.removeItem(k))
    navigate('/dashboard')
  }

  return (
    <div style={{
      minHeight: '100vh',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center',
      background: 'var(--bg)',
      padding: '24px',
    }}>
      <div style={{ maxWidth: 720, width: '100%' }}>
        {/* Logo */}
        <div style={{ textAlign: 'center', marginBottom: 32 }}>
          <svg width="48" height="48" viewBox="0 0 64 64" style={{ marginBottom: 8 }}>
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
          <h1 style={{ fontSize: 24, fontWeight: 700, color: 'var(--text-heading)', margin: '0 0 4px' }}>
            Welcome to ISO <span style={{ color: '#7bc03b' }}>BPMS</span>
          </h1>
          <p style={{ color: 'var(--text-light)', fontSize: 14, margin: 0 }}>
            Let's set up your workspace
          </p>
        </div>

        {/* Step: Choose */}
        {step === 'choose' && (
          <>
            {/* AI Setup Option */}
            <div style={{
              background: 'var(--bg-card)',
              border: '2px solid var(--primary)',
              borderRadius: 12,
              padding: 20,
              marginBottom: 24,
            }}>
              <h2 style={{ fontSize: 16, fontWeight: 600, margin: '0 0 8px', color: 'var(--text-heading)' }}>
                Describe your business
              </h2>
              <p style={{ fontSize: 13, color: 'var(--text-light)', margin: '0 0 12px' }}>
                Tell us what you do and AI will set up the perfect workspace for you.
              </p>
              <textarea
                value={aiDescription}
                onChange={e => setAiDescription(e.target.value)}
                placeholder="e.g., We're a consulting firm with 15 people. We need to track clients, projects, timesheets, and invoices."
                rows={3}
                style={{
                  width: '100%',
                  padding: '10px 12px',
                  border: '1px solid var(--border)',
                  borderRadius: 8,
                  background: 'var(--bg-input)',
                  color: 'var(--text)',
                  fontSize: 14,
                  resize: 'vertical',
                  marginBottom: 12,
                  fontFamily: 'inherit',
                }}
              />
              <button
                onClick={handleAiSetup}
                disabled={!aiDescription.trim()}
                style={{
                  background: 'var(--primary)',
                  color: 'var(--text-on-primary)',
                  border: 'none',
                  borderRadius: 8,
                  padding: '10px 24px',
                  fontSize: 14,
                  fontWeight: 600,
                  cursor: aiDescription.trim() ? 'pointer' : 'default',
                  opacity: aiDescription.trim() ? 1 : 0.5,
                }}
              >
                Set up with AI
              </button>
            </div>

            {/* Or pick a template */}
            <div style={{ textAlign: 'center', margin: '16px 0', color: 'var(--text-light)', fontSize: 13 }}>
              — or pick an industry template —
            </div>

            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(160px, 1fr))',
              gap: 12,
              marginBottom: 24,
            }}>
              {templates.map(tmpl => (
                <div
                  key={tmpl.key}
                  onClick={() => setSelectedTemplate(selectedTemplate === tmpl.key ? null : tmpl.key)}
                  style={{
                    background: 'var(--bg-card)',
                    border: selectedTemplate === tmpl.key ? '2px solid var(--primary)' : '1px solid var(--border)',
                    borderRadius: 10,
                    padding: 14,
                    cursor: 'pointer',
                    transition: 'border-color 0.15s, transform 0.1s',
                    transform: selectedTemplate === tmpl.key ? 'scale(1.02)' : 'none',
                  }}
                >
                  <div style={{ marginBottom: 8 }}>
                    <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="var(--primary)" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                      <path d={tmpl.icon} />
                    </svg>
                  </div>
                  <div style={{ fontWeight: 600, fontSize: 13, color: 'var(--text-heading)', marginBottom: 4 }}>
                    {tmpl.label}
                  </div>
                  <div style={{ fontSize: 11, color: 'var(--text-light)', lineHeight: 1.4 }}>
                    {tmpl.modules.length} modules
                  </div>
                </div>
              ))}
            </div>

            {selectedTemplate && (
              <div style={{ textAlign: 'center', marginBottom: 16 }}>
                <p style={{ fontSize: 13, color: 'var(--text-light)', marginBottom: 12 }}>
                  {templates.find(t => t.key === selectedTemplate)?.description}
                </p>
                <button
                  onClick={() => handleTemplateInstall(selectedTemplate)}
                  style={{
                    background: 'var(--primary)',
                    color: 'var(--text-on-primary)',
                    border: 'none',
                    borderRadius: 8,
                    padding: '10px 32px',
                    fontSize: 14,
                    fontWeight: 600,
                    cursor: 'pointer',
                  }}
                >
                  Install {templates.find(t => t.key === selectedTemplate)?.label} Template
                </button>
              </div>
            )}

            <div style={{ textAlign: 'center' }}>
              <button
                onClick={handleSkip}
                style={{
                  background: 'none',
                  border: 'none',
                  color: 'var(--text-light)',
                  fontSize: 13,
                  cursor: 'pointer',
                  textDecoration: 'underline',
                }}
              >
                Skip — I'll set up later
              </button>
            </div>
          </>
        )}

        {/* Step: Installing */}
        {step === 'installing' && (
          <div style={{
            background: 'var(--bg-card)',
            border: '1px solid var(--border)',
            borderRadius: 12,
            padding: 32,
            textAlign: 'center',
          }}>
            <div style={{
              width: 48,
              height: 48,
              border: '3px solid var(--border)',
              borderTopColor: 'var(--primary)',
              borderRadius: '50%',
              margin: '0 auto 16px',
              animation: 'spin 1s linear infinite',
            }} />
            <h2 style={{ fontSize: 18, fontWeight: 600, margin: '0 0 8px' }}>Setting up your workspace</h2>
            <p style={{ fontSize: 13, color: 'var(--text-light)', margin: 0, maxWidth: 400, marginInline: 'auto', whiteSpace: 'pre-wrap' }}>
              {installProgress}
            </p>
            <style>{`@keyframes spin { to { transform: rotate(360deg); } }`}</style>
          </div>
        )}

        {/* Step: Done */}
        {step === 'done' && (
          <div style={{
            background: 'var(--bg-card)',
            border: '1px solid var(--border)',
            borderRadius: 12,
            padding: 32,
            textAlign: 'center',
          }}>
            <div style={{ fontSize: 48, marginBottom: 16 }}>&#10003;</div>
            <h2 style={{ fontSize: 20, fontWeight: 600, margin: '0 0 8px' }}>Your workspace is ready!</h2>
            <p style={{ fontSize: 13, color: 'var(--text-light)', margin: '0 0 20px', maxWidth: 400, marginInline: 'auto', whiteSpace: 'pre-wrap' }}>
              {installProgress}
            </p>
            <button
              onClick={handleFinish}
              style={{
                background: 'var(--primary)',
                color: 'var(--text-on-primary)',
                border: 'none',
                borderRadius: 8,
                padding: '12px 40px',
                fontSize: 15,
                fontWeight: 600,
                cursor: 'pointer',
              }}
            >
              Go to Dashboard
            </button>
          </div>
        )}

        {/* Step: AI input */}
        {step === 'ai' && (
          <div style={{
            background: 'var(--bg-card)',
            border: '1px solid var(--border)',
            borderRadius: 12,
            padding: 24,
          }}>
            <h2 style={{ fontSize: 18, fontWeight: 600, margin: '0 0 12px' }}>Describe your business</h2>
            <textarea
              value={aiDescription}
              onChange={e => setAiDescription(e.target.value)}
              placeholder="What does your business do? What do you need to track?"
              rows={4}
              autoFocus
              style={{
                width: '100%',
                padding: '10px 12px',
                border: '1px solid var(--border)',
                borderRadius: 8,
                background: 'var(--bg-input)',
                color: 'var(--text)',
                fontSize: 14,
                resize: 'vertical',
                marginBottom: 12,
                fontFamily: 'inherit',
              }}
            />
            <div style={{ display: 'flex', gap: 8 }}>
              <button onClick={handleAiSetup} disabled={!aiDescription.trim()} className="btn btn-primary">
                Set up workspace
              </button>
              <button onClick={() => setStep('choose')} className="btn btn-ghost">Back</button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
