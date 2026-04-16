import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useLocale } from '../hooks/useLocale'
import TascoLogo from '../components/TascoLogo'

type Step = 'welcome' | 'features' | 'ready'

const ROLES = [
  { key: 'training_manager', icon: 'M12 6.042A8.967 8.967 0 0 0 6 3.75c-1.052 0-2.062.18-3 .512v14.25A8.987 8.987 0 0 1 6 18c2.305 0 4.408.867 6 2.292m0-14.25a8.966 8.966 0 0 1 6-2.292c1.052 0 2.062.18 3 .512v14.25A8.987 8.987 0 0 0 18 18a8.967 8.967 0 0 0-6 2.292m0-14.25v14.25' },
  { key: 'content_creator', icon: 'M16.862 4.487l1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0 1 15.75 21H5.25A2.25 2.25 0 0 1 3 18.75V8.25A2.25 2.25 0 0 1 5.25 6H10' },
  { key: 'department_head', icon: 'M18 18.72a9.094 9.094 0 0 0 3.741-.479 3 3 0 0 0-4.682-2.72m.94 3.198l.001.031c0 .225-.012.447-.037.666A11.944 11.944 0 0 1 12 21c-2.17 0-4.207-.576-5.963-1.584A6.062 6.062 0 0 1 6 18.719m12 0a5.971 5.971 0 0 0-.941-3.197m0 0A5.995 5.995 0 0 0 12 12.75a5.995 5.995 0 0 0-5.058 2.772m0 0a3 3 0 0 0-4.681 2.72 8.986 8.986 0 0 0 3.74.477m.94-3.197a5.971 5.971 0 0 0-.94 3.197M15 6.75a3 3 0 1 1-6 0 3 3 0 0 1 6 0zm6 3a2.25 2.25 0 1 1-4.5 0 2.25 2.25 0 0 1 4.5 0zm-13.5 0a2.25 2.25 0 1 1-4.5 0 2.25 2.25 0 0 1 4.5 0z' },
  { key: 'hr_specialist', icon: 'M15 9h3.75M15 12h3.75M15 15h3.75M4.5 19.5h15a2.25 2.25 0 0 0 2.25-2.25V6.75A2.25 2.25 0 0 0 19.5 4.5h-15a2.25 2.25 0 0 0-2.25 2.25v10.5A2.25 2.25 0 0 0 4.5 19.5zm6-10.125a1.875 1.875 0 1 1-3.75 0 1.875 1.875 0 0 1 3.75 0zm1.294 6.336a6.721 6.721 0 0 1-3.17.789 6.721 6.721 0 0 1-3.168-.789 3.376 3.376 0 0 1 6.338 0z' },
]

const FEATURES = [
  {
    key: 'ai_generation',
    icon: 'M9.813 15.904L9 18.75l-.813-2.846a4.5 4.5 0 0 0-3.09-3.09L2.25 12l2.846-.813a4.5 4.5 0 0 0 3.09-3.09L9 5.25l.813 2.846a4.5 4.5 0 0 0 3.09 3.09L15.75 12l-2.846.813a4.5 4.5 0 0 0-3.09 3.09zM18.259 8.715L18 9.75l-.259-1.035a3.375 3.375 0 0 0-2.455-2.456L14.25 6l1.036-.259a3.375 3.375 0 0 0 2.455-2.456L18 2.25l.259 1.035a3.375 3.375 0 0 0 2.456 2.456L21.75 6l-1.035.259a3.375 3.375 0 0 0-2.456 2.456zM16.894 20.567L16.5 21.75l-.394-1.183a2.25 2.25 0 0 0-1.423-1.423L13.5 18.75l1.183-.394a2.25 2.25 0 0 0 1.423-1.423l.394-1.183.394 1.183a2.25 2.25 0 0 0 1.423 1.423l1.183.394-1.183.394a2.25 2.25 0 0 0-1.423 1.423z',
    color: 'var(--accent)',
  },
  {
    key: 'review_approve',
    icon: 'M9 12.75L11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0z',
    color: 'var(--secondary)',
  },
  {
    key: 'export_distribute',
    icon: 'M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5M16.5 12L12 16.5m0 0L7.5 12m4.5 4.5V3',
    color: '#e97a1f',
  },
]

const FIRST_ACTIONS = [
  { key: 'create_course', icon: 'M12 4.5v15m7.5-7.5h-15', route: '/learnforge' },
  { key: 'upload_docs', icon: 'M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5', route: '/learnforge' },
  { key: 'explore_platform', icon: 'M2.036 12.322a1.012 1.012 0 0 1 0-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178zM15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0z', route: '/ai' },
]

export default function OnboardingPage() {
  const navigate = useNavigate()
  const { t } = useLocale()
  const [step, setStep] = useState<Step>('welcome')
  const [selectedRole, setSelectedRole] = useState<string | null>(null)

  const handleGetStarted = (route: string) => {
    if (selectedRole) {
      localStorage.setItem('learnforge_role', selectedRole)
    }
    localStorage.setItem('learnforge_onboarded', '1')
    navigate(route)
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
      <div style={{ maxWidth: 680, width: '100%' }}>
        {/* Logo header */}
        <div style={{ textAlign: 'center', marginBottom: 32 }}>
          <div style={{ marginBottom: 12 }}>
            <TascoLogo height={36} />
          </div>
          <span style={{
            display: 'block',
            fontSize: '11px',
            fontWeight: 600,
            color: 'var(--text-light)',
            letterSpacing: '1.5px',
            textTransform: 'uppercase',
            marginBottom: 4,
          }}>
            LearnForge AI
          </span>
        </div>

        {/* Progress indicator */}
        <div style={{
          display: 'flex',
          justifyContent: 'center',
          gap: 8,
          marginBottom: 32,
        }}>
          {(['welcome', 'features', 'ready'] as Step[]).map((s, i) => (
            <div
              key={s}
              style={{
                width: step === s ? 24 : 8,
                height: 8,
                borderRadius: 4,
                background: i <= ['welcome', 'features', 'ready'].indexOf(step)
                  ? 'var(--primary)'
                  : 'var(--border)',
                transition: 'all 0.3s ease',
              }}
            />
          ))}
        </div>

        {/* ─── Step 1: Welcome ─── */}
        {step === 'welcome' && (
          <div style={{ animation: 'fadeIn 0.3s ease' }}>
            <div style={{ textAlign: 'center', marginBottom: 28 }}>
              <h1 style={{
                fontSize: 26,
                fontWeight: 700,
                color: 'var(--text-heading)',
                margin: '0 0 8px',
                lineHeight: 1.3,
              }}>
                {t('ob_welcome_title')}
              </h1>
              <p style={{
                color: 'var(--text-light)',
                fontSize: 15,
                margin: 0,
                maxWidth: 480,
                marginInline: 'auto',
                lineHeight: 1.6,
              }}>
                {t('ob_welcome_desc')}
              </p>
            </div>

            {/* Role selection */}
            <div style={{ marginBottom: 24 }}>
              <p style={{
                fontSize: 13,
                fontWeight: 600,
                color: 'var(--text-heading)',
                marginBottom: 12,
                textAlign: 'center',
              }}>
                {t('ob_role_prompt')}
              </p>
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(2, 1fr)',
                gap: 10,
              }}>
                {ROLES.map(role => {
                  const isSelected = selectedRole === role.key
                  return (
                    <div
                      key={role.key}
                      onClick={() => setSelectedRole(isSelected ? null : role.key)}
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 12,
                        padding: '12px 16px',
                        background: isSelected ? 'var(--primary-light)' : 'var(--bg-card)',
                        border: isSelected ? '2px solid var(--primary)' : '1px solid var(--border)',
                        borderRadius: 10,
                        cursor: 'pointer',
                        transition: 'all 0.15s ease',
                      }}
                    >
                      <svg width="20" height="20" viewBox="0 0 24 24" fill="none"
                        stroke={isSelected ? 'var(--primary)' : 'var(--text-light)'}
                        strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                        <path d={role.icon} />
                      </svg>
                      <div>
                        <div style={{
                          fontSize: 13,
                          fontWeight: 600,
                          color: isSelected ? 'var(--primary)' : 'var(--text-heading)',
                        }}>
                          {t(`ob_role_${role.key}`)}
                        </div>
                        <div style={{ fontSize: 11, color: 'var(--text-light)', lineHeight: 1.3 }}>
                          {t(`ob_role_${role.key}_desc`)}
                        </div>
                      </div>
                    </div>
                  )
                })}
              </div>
            </div>

            <div style={{ display: 'flex', justifyContent: 'center', gap: 12 }}>
              <button
                onClick={() => setStep('features')}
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
                {t('ob_continue')}
              </button>
            </div>
          </div>
        )}

        {/* ─── Step 2: Features ─── */}
        {step === 'features' && (
          <div style={{ animation: 'fadeIn 0.3s ease' }}>
            <div style={{ textAlign: 'center', marginBottom: 24 }}>
              <h2 style={{
                fontSize: 22,
                fontWeight: 700,
                color: 'var(--text-heading)',
                margin: '0 0 6px',
              }}>
                {t('ob_features_title')}
              </h2>
              <p style={{ color: 'var(--text-light)', fontSize: 14, margin: 0 }}>
                {t('ob_features_desc')}
              </p>
            </div>

            <div style={{ display: 'flex', flexDirection: 'column', gap: 12, marginBottom: 28 }}>
              {FEATURES.map((feat, i) => (
                <div
                  key={feat.key}
                  style={{
                    display: 'flex',
                    gap: 16,
                    padding: '18px 20px',
                    background: 'var(--bg-card)',
                    border: '1px solid var(--border)',
                    borderRadius: 12,
                    alignItems: 'flex-start',
                    animation: `fadeIn 0.3s ease ${i * 0.1}s both`,
                  }}
                >
                  <div style={{
                    width: 40,
                    height: 40,
                    borderRadius: 10,
                    background: `${feat.color}14`,
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    flexShrink: 0,
                  }}>
                    <svg width="20" height="20" viewBox="0 0 24 24" fill="none"
                      stroke={feat.color} strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                      <path d={feat.icon} />
                    </svg>
                  </div>
                  <div>
                    <div style={{
                      fontSize: 14,
                      fontWeight: 600,
                      color: 'var(--text-heading)',
                      marginBottom: 4,
                    }}>
                      {t(`ob_feat_${feat.key}`)}
                    </div>
                    <div style={{
                      fontSize: 13,
                      color: 'var(--text-light)',
                      lineHeight: 1.5,
                    }}>
                      {t(`ob_feat_${feat.key}_desc`)}
                    </div>
                  </div>
                </div>
              ))}
            </div>

            {/* Pipeline preview */}
            <div style={{
              background: 'var(--bg-card)',
              border: '1px solid var(--border)',
              borderRadius: 12,
              padding: '16px 20px',
              marginBottom: 28,
            }}>
              <div style={{
                fontSize: 12,
                fontWeight: 600,
                color: 'var(--text-light)',
                textTransform: 'uppercase',
                letterSpacing: '0.5px',
                marginBottom: 12,
              }}>
                {t('ob_pipeline_title')}
              </div>
              <div style={{
                display: 'flex',
                alignItems: 'center',
                gap: 4,
                flexWrap: 'wrap',
              }}>
                {[
                  'ob_pipe_parse', 'ob_pipe_outline', 'ob_pipe_review',
                  'ob_pipe_lessons', 'ob_pipe_quizzes', 'ob_pipe_glossary',
                  'ob_pipe_media', 'ob_pipe_package',
                ].map((key, i, arr) => (
                  <div key={key} style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                    <span style={{
                      fontSize: 11,
                      fontWeight: 500,
                      color: 'var(--text)',
                      padding: '3px 8px',
                      background: 'var(--primary-light)',
                      borderRadius: 4,
                      whiteSpace: 'nowrap',
                    }}>
                      {t(key)}
                    </span>
                    {i < arr.length - 1 && (
                      <svg width="12" height="12" viewBox="0 0 24 24" fill="none"
                        stroke="var(--text-light)" strokeWidth="2" strokeLinecap="round">
                        <path d="M9 5l7 7-7 7" />
                      </svg>
                    )}
                  </div>
                ))}
              </div>
            </div>

            <div style={{ display: 'flex', justifyContent: 'center', gap: 12 }}>
              <button
                onClick={() => setStep('welcome')}
                style={{
                  background: 'none',
                  border: '1px solid var(--border)',
                  borderRadius: 8,
                  padding: '10px 24px',
                  fontSize: 14,
                  color: 'var(--text)',
                  cursor: 'pointer',
                }}
              >
                {t('back')}
              </button>
              <button
                onClick={() => setStep('ready')}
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
                {t('ob_continue')}
              </button>
            </div>
          </div>
        )}

        {/* ─── Step 3: Ready ─── */}
        {step === 'ready' && (
          <div style={{ animation: 'fadeIn 0.3s ease' }}>
            <div style={{ textAlign: 'center', marginBottom: 28 }}>
              <h2 style={{
                fontSize: 22,
                fontWeight: 700,
                color: 'var(--text-heading)',
                margin: '0 0 6px',
              }}>
                {t('ob_ready_title')}
              </h2>
              <p style={{ color: 'var(--text-light)', fontSize: 14, margin: 0 }}>
                {t('ob_ready_desc')}
              </p>
            </div>

            <div style={{
              display: 'flex',
              flexDirection: 'column',
              gap: 10,
              marginBottom: 28,
            }}>
              {FIRST_ACTIONS.map(action => (
                <button
                  key={action.key}
                  onClick={() => handleGetStarted(action.route)}
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 14,
                    padding: '16px 20px',
                    background: action.key === 'create_course' ? 'var(--primary)' : 'var(--bg-card)',
                    color: action.key === 'create_course' ? 'var(--text-on-primary)' : 'var(--text)',
                    border: action.key === 'create_course' ? 'none' : '1px solid var(--border)',
                    borderRadius: 12,
                    cursor: 'pointer',
                    textAlign: 'left',
                    width: '100%',
                    fontSize: 14,
                    transition: 'all 0.15s ease',
                  }}
                >
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none"
                    stroke={action.key === 'create_course' ? 'var(--text-on-primary)' : 'var(--primary)'}
                    strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                    <path d={action.icon} />
                  </svg>
                  <div>
                    <div style={{ fontWeight: 600, marginBottom: 2 }}>
                      {t(`ob_action_${action.key}`)}
                    </div>
                    <div style={{
                      fontSize: 12,
                      opacity: 0.75,
                      lineHeight: 1.4,
                    }}>
                      {t(`ob_action_${action.key}_desc`)}
                    </div>
                  </div>
                </button>
              ))}
            </div>

            <div style={{ display: 'flex', justifyContent: 'center', gap: 12 }}>
              <button
                onClick={() => setStep('features')}
                style={{
                  background: 'none',
                  border: '1px solid var(--border)',
                  borderRadius: 8,
                  padding: '10px 24px',
                  fontSize: 14,
                  color: 'var(--text)',
                  cursor: 'pointer',
                }}
              >
                {t('back')}
              </button>
            </div>
          </div>
        )}

        <style>{`
          @keyframes fadeIn {
            from { opacity: 0; transform: translateY(8px); }
            to { opacity: 1; transform: translateY(0); }
          }
        `}</style>
      </div>
    </div>
  )
}
