import { useState, useEffect, useCallback, useRef } from 'react'
import { IconPlus, IconTrash, IconHeartbeat, IconPlugConnected, IconBrandTelegram, IconBrandSlack, IconBrandDiscord, IconMail, IconBrandWhatsapp, IconWebhook, IconMessageCircle, IconQrcode, IconRefresh } from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'
import { getValidToken } from '../graphql/client'

interface ChannelInstance {
  id: string
  tenant_id: string
  channel_type: string
  name: string
  enabled: boolean
  health_status: string
  health_message?: string
  created_at?: string
}

interface ChannelType {
  type: string
  label: string
  required_fields: string[]
}

const CHANNEL_ICONS: Record<string, React.ElementType> = {
  telegram: IconBrandTelegram,
  slack: IconBrandSlack,
  discord: IconBrandDiscord,
  email: IconMail,
  email_channel: IconMail,
  whatsapp: IconBrandWhatsapp,
  whatsapp_web: IconBrandWhatsapp,
  webhook: IconWebhook,
}

// All supported channel types with required config fields — matches gateway
// /admin/channel-types but embedded as fallback when gateway is not connected
const CHANNEL_CONFIG: Record<string, { label: string; group: string; required: string[]; optional?: string[] }> = {
  telegram:        { label: 'Telegram',          group: 'Popular',       required: ['token'] },
  slack:           { label: 'Slack',             group: 'Popular',       required: ['bot_token'], optional: ['app_token', 'signing_secret'] },
  discord:         { label: 'Discord',           group: 'Popular',       required: ['token'] },
  whatsapp:        { label: 'WhatsApp Cloud API',group: 'Popular',       required: ['token', 'phone_number_id'], optional: ['verify_token'] },
  zalo_oa:         { label: 'Zalo OA',           group: 'Popular',       required: ['oa_access_token', 'app_id'], optional: ['refresh_token', 'secret_key', 'oa_secret_key'] },
  zalo_zns:        { label: 'Zalo ZNS',          group: 'Popular',       required: ['app_id', 'secret_key', 'access_token'], optional: ['template_id'] },
  zalo_personal:   { label: 'Zalo Personal',     group: 'Popular',       required: [], optional: [] },
  email_channel:   { label: 'Email (IMAP/SMTP)', group: 'Popular',       required: ['smtp_host', 'smtp_user', 'smtp_password', 'imap_host'], optional: ['smtp_port', 'imap_port', 'from_address'] },
  lark:            { label: 'Lark / Feishu',     group: 'Asia',          required: ['app_id', 'app_secret'] },
  dingtalk:        { label: 'DingTalk',          group: 'Asia',          required: ['app_key', 'app_secret'] },
  wecom:           { label: 'WeCom',             group: 'Asia',          required: ['corp_id', 'agent_id', 'secret'] },
  qq:              { label: 'QQ',                group: 'Asia',          required: ['app_id', 'token'] },
  wati:            { label: 'Wati',              group: 'Asia',          required: ['api_url', 'token'] },
  mochat:          { label: 'MoChat',            group: 'Asia',          required: ['api_url', 'token'] },
  linq:            { label: 'Linq',              group: 'Asia',          required: ['api_key'] },
  twitter:         { label: 'Twitter / X',       group: 'Social',        required: ['api_key', 'api_secret', 'access_token', 'access_secret'] },
  bluesky:         { label: 'Bluesky',           group: 'Social',        required: ['handle', 'password'] },
  reddit:          { label: 'Reddit',            group: 'Social',        required: ['client_id', 'client_secret', 'username', 'password'] },
  mattermost:      { label: 'Mattermost',        group: 'Collaboration', required: ['server_url', 'token'] },
  nextcloud_talk:  { label: 'Nextcloud Talk',    group: 'Collaboration', required: ['server_url', 'username', 'password'] },
  notion:          { label: 'Notion',            group: 'Collaboration', required: ['token'] },
  matrix:          { label: 'Matrix / Element',  group: 'Collaboration', required: ['homeserver_url', 'access_token'] },
  signal:          { label: 'Signal',            group: 'Messaging',     required: ['signal_cli_url', 'phone_number'] },
  imessage:        { label: 'iMessage',          group: 'Messaging',     required: ['db_path'] },
  whatsapp_web:    { label: 'WhatsApp Web',      group: 'Messaging',     required: ['session_path'] },
  webhook:         { label: 'Webhook',           group: 'Integration',   required: [], optional: ['webhook_secret', 'callback_url'] },
  gmail_push:      { label: 'Gmail Push',        group: 'Integration',   required: ['credentials_json'] },
  mqtt:            { label: 'MQTT',              group: 'Integration',   required: ['broker_url', 'topic'], optional: ['username', 'password'] },
  nostr:           { label: 'Nostr',             group: 'Integration',   required: ['private_key'] },
}

// Group the channel config for the optgroup dropdown
const CHANNEL_GROUPS = ['Popular', 'Asia', 'Social', 'Collaboration', 'Messaging', 'Integration']
const ALL_CHANNEL_TYPES = CHANNEL_GROUPS.map(group => ({
  group,
  items: Object.entries(CHANNEL_CONFIG)
    .filter(([, c]) => c.group === group)
    .map(([value, c]) => ({ value, label: c.label })),
}))

const HEALTH_COLORS: Record<string, { bg: string; text: string }> = {
  healthy: { bg: 'var(--success-bg)', text: 'var(--success-text)' },
  unhealthy: { bg: 'var(--error-bg)', text: 'var(--error-text)' },
  unknown: { bg: 'var(--neutral-bg)', text: 'var(--neutral-text)' },
}

export default function SettingsChannelsPage() {
  const { t } = useLocale()
  const [channels, setChannels] = useState<ChannelInstance[]>([])
  const [channelTypes, setChannelTypes] = useState<ChannelType[]>([])
  const [loading, setLoading] = useState(true)
  const [showCreate, setShowCreate] = useState(false)
  const [createForm, setCreateForm] = useState({ channel_type: '', name: '', config: {} as Record<string, string> })
  const [saving, setSaving] = useState(false)
  const [testing, setTesting] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  // Zalo QR flow state
  const [_qrSessionId, setQrSessionId] = useState<string | null>(null)
  const [qrCodeBase64, setQrCodeBase64] = useState<string | null>(null)
  const [qrStatus, setQrStatus] = useState<'idle' | 'loading' | 'waiting_scan' | 'waiting_confirm' | 'success' | 'failed'>('idle')
  const qrPollRef = useRef<ReturnType<typeof setInterval> | null>(null)

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

  const metaFetch = useCallback(async (query: string, variables?: Record<string, unknown>) => {
    const token = await getValidToken()
    const res = await fetch(`${API_URL}/metadata`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ query, variables }),
    })
    return res.json()
  }, [API_URL])

  const fetchChannels = useCallback(async () => {
    try {
      const [chRes, typesRes] = await Promise.all([
        metaFetch('{ channels { id tenant_id channel_type name enabled health_status health_message created_at } }'),
        metaFetch('{ channelTypes { channel_type display_name required_config optional_config } }'),
      ])
      setChannels(chRes?.data || [])
      // Map gateway field names to frontend interface
      const rawTypes = typesRes?.data || []
      setChannelTypes(rawTypes.map((ct: Record<string, unknown>) => ({
        type: ct.channel_type || ct.type || '',
        label: ct.display_name || ct.label || '',
        required_fields: ct.required_config || ct.required_fields || [],
      })))
    } catch (e) {
      console.error('fetch channels:', e)
    } finally {
      setLoading(false)
    }
  }, [metaFetch])

  useEffect(() => { fetchChannels() }, [fetchChannels])

  const stopQrPolling = useCallback(() => {
    if (qrPollRef.current) {
      // Support both setInterval and { cancel } patterns
      if (typeof (qrPollRef.current as any).cancel === 'function') {
        (qrPollRef.current as any).cancel()
      } else {
        clearInterval(qrPollRef.current)
      }
      qrPollRef.current = null
    }
  }, [])

  const resetQrState = useCallback(() => {
    stopQrPolling()
    setQrSessionId(null)
    setQrCodeBase64(null)
    setQrStatus('idle')
  }, [stopQrPolling])

  const startZaloQR = useCallback(async () => {
    setQrStatus('loading')
    setError(null)
    setQrCodeBase64(null)
    setQrSessionId(null)
    stopQrPolling()
    try {
      const res = await metaFetch('mutation { startZaloQR }')
      if (res?.errors?.[0]) {
        setError(res.errors[0].message)
        setQrStatus('failed')
        return
      }
      const data = res?.data
      if (!data?.session_id || !data?.qr_code_base64) {
        setError(t('channels_qr_not_configured'))
        setQrStatus('failed')
        return
      }
      setQrSessionId(data.session_id)
      setQrCodeBase64(data.qr_code_base64)
      setQrStatus('waiting_scan')

      // Start sequential polling — each poll waits for the previous to complete
      // Gateway polls Zalo's long-poll endpoint (up to 8s timeout per call)
      let polling = true
      qrPollRef.current = { cancel: () => { polling = false } } as unknown as ReturnType<typeof setInterval>
      const channelName = createForm.name || 'Zalo Personal'
      const doPoll = async () => {
        while (polling) {
          try {
            const pollRes = await metaFetch('mutation($sessionId: String!) { pollZaloQR(sessionId: $sessionId) }', { sessionId: data.session_id })
            const pollData = pollRes?.data
            if (!pollData || !polling) break
            if (pollData.status === 'waiting_confirm') {
              setQrStatus('waiting_confirm')
            } else if (pollData.status === 'success') {
              setQrStatus('success')
              polling = false
              // Auto-create channel with credentials
              const creds = pollData.credentials || {}
              setSaving(true)
              try {
                const createRes = await metaFetch(
                  'mutation($input: CreateChannelInput!) { createChannel(input: $input) { id } }',
                  { input: { channel_type: 'zalo_personal', name: channelName, config: creds, enabled: true } }
                )
                if (createRes?.errors?.[0]) {
                  setError(createRes.errors[0].message)
                } else {
                  setShowCreate(false)
                  setCreateForm({ channel_type: '', name: '', config: {} })
                  resetQrState()
                  fetchChannels()
                }
              } catch (e: any) {
                setError(e.message)
              } finally {
                setSaving(false)
              }
              return
            } else if (pollData.status === 'failed') {
              setQrStatus('failed')
              setError(pollData.error || t('channels_qr_failed'))
              polling = false
              return
            }
          } catch {
            // ignore poll errors, keep trying
          }
          // Wait 1s between polls (gateway handles the long-poll timeout internally)
          if (polling) await new Promise(r => setTimeout(r, 1000))
        }
      }
      doPoll()
    } catch (e: any) {
      setError(e.message)
      setQrStatus('failed')
    }
  }, [metaFetch, createForm.name, stopQrPolling, resetQrState, fetchChannels, t])

  // Cleanup polling on unmount
  useEffect(() => () => { stopQrPolling() }, [stopQrPolling])

  const handleCreate = async () => {
    if (!createForm.channel_type || !createForm.name) return
    setSaving(true)
    setError(null)
    try {
      const res = await metaFetch(
        'mutation($input: CreateChannelInput!) { createChannel(input: $input) { id } }',
        { input: { channel_type: createForm.channel_type, name: createForm.name, config: createForm.config, enabled: true } }
      )
      if (res?.errors?.[0]) {
        setError(res.errors[0].message)
      } else {
        setShowCreate(false)
        setCreateForm({ channel_type: '', name: '', config: {} })
        fetchChannels()
      }
    } catch (e: any) {
      setError(e.message)
    } finally {
      setSaving(false)
    }
  }

  const handleDelete = async (id: string, name: string) => {
    if (!confirm(`Delete channel "${name}"?`)) return
    try {
      await metaFetch('mutation($id: ID!) { deleteChannel(id: $id) }', { id })
      fetchChannels()
    } catch (e) {
      console.error('delete channel:', e)
    }
  }

  const handleTest = async (id: string) => {
    setTesting(id)
    try {
      const res = await metaFetch('{ testChannel(id: $id) { healthy message } }', { id })
      const result = res?.data
      // Update local state with health result
      setChannels(prev => prev.map(ch =>
        ch.id === id ? { ...ch, health_status: result?.healthy ? 'healthy' : 'unhealthy', health_message: result?.message } : ch
      ))
    } catch (e) {
      console.error('test channel:', e)
    } finally {
      setTesting(null)
    }
  }

  // Resolve required config fields: prefer gateway API, fallback to embedded CHANNEL_CONFIG
  const selectedType = channelTypes.find(ct => ct.type === createForm.channel_type)
  const configFields = selectedType?.required_fields
    || CHANNEL_CONFIG[createForm.channel_type]?.required
    || []
  const optionalFields = CHANNEL_CONFIG[createForm.channel_type]?.optional || []

  if (loading) {
    return <div style={{ padding: '2rem', color: 'var(--text-light)' }}>{t('loading')}</div>
  }

  return (
    <div style={{ maxWidth: 800 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem' }}>
        <div>
          <h2 style={{ margin: 0, color: 'var(--text-heading)', fontSize: '1.25rem' }}>{t('channels_title')}</h2>
          <p style={{ margin: '0.25rem 0 0', color: 'var(--text-light)', fontSize: '0.85rem' }}>
            {t('channels_description')}
          </p>
        </div>
        <button
          onClick={() => setShowCreate(true)}
          style={{
            display: 'flex', alignItems: 'center', gap: 6,
            padding: '8px 16px', background: 'var(--primary)', color: 'var(--text-on-primary)',
            border: 'none', borderRadius: 8, cursor: 'pointer', fontSize: '0.85rem', fontWeight: 500,
          }}
        >
          <IconPlus size={16} /> {t('channels_add')}
        </button>
      </div>

      {channels.length === 0 ? (
        <div style={{
          padding: '3rem 2rem', textAlign: 'center', color: 'var(--text-light)',
          background: 'var(--bg-card)', borderRadius: 12, border: '1px solid var(--border)',
        }}>
          <IconPlugConnected size={48} stroke={1} style={{ opacity: 0.4, marginBottom: '1rem' }} />
          <p style={{ margin: 0, fontSize: '0.95rem' }}>{t('channels_empty')}</p>
          <p style={{ margin: '0.5rem 0 0', fontSize: '0.8rem' }}>{t('channels_empty_hint')}</p>
        </div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {channels.map(ch => {
            const Icon = CHANNEL_ICONS[ch.channel_type] || IconMessageCircle
            const health = HEALTH_COLORS[ch.health_status] || HEALTH_COLORS.unknown
            return (
              <div key={ch.id} style={{
                display: 'flex', alignItems: 'center', gap: 12,
                padding: '12px 16px', background: 'var(--bg-card)', borderRadius: 10,
                border: '1px solid var(--border)',
              }}>
                <Icon size={24} stroke={1.5} style={{ color: 'var(--primary)', flexShrink: 0 }} />
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ fontWeight: 500, color: 'var(--text)', fontSize: '0.9rem' }}>{ch.name}</div>
                  <div style={{ fontSize: '0.78rem', color: 'var(--text-light)' }}>{ch.channel_type}</div>
                </div>
                <span style={{
                  padding: '2px 8px', borderRadius: 6, fontSize: '0.75rem', fontWeight: 500,
                  background: health.bg, color: health.text,
                }}>
                  {ch.health_status}
                </span>
                <button
                  onClick={() => handleTest(ch.id)}
                  disabled={testing === ch.id}
                  title={t('channels_test')}
                  style={{
                    background: 'none', border: '1px solid var(--border)', borderRadius: 6,
                    padding: '4px 8px', cursor: 'pointer', color: 'var(--text-light)',
                    opacity: testing === ch.id ? 0.5 : 1,
                  }}
                >
                  <IconHeartbeat size={16} />
                </button>
                <button
                  onClick={() => handleDelete(ch.id, ch.name)}
                  title={t('delete')}
                  style={{
                    background: 'none', border: '1px solid var(--border)', borderRadius: 6,
                    padding: '4px 8px', cursor: 'pointer', color: 'var(--danger)',
                  }}
                >
                  <IconTrash size={16} />
                </button>
              </div>
            )
          })}
        </div>
      )}

      {/* Create Channel Dialog */}
      {showCreate && (
        <div style={{
          position: 'fixed', inset: 0, background: 'var(--overlay)', display: 'flex',
          alignItems: 'center', justifyContent: 'center', zIndex: 1000,
        }} onClick={() => setShowCreate(false)}>
          <div
            onClick={e => e.stopPropagation()}
            style={{
              background: 'var(--bg-card)', borderRadius: 12, padding: '1.5rem', width: 440,
              border: '1px solid var(--border)', boxShadow: 'var(--shadow-lg)',
            }}
          >
            <h3 style={{ margin: '0 0 1rem', color: 'var(--text-heading)' }}>{t('channels_add')}</h3>

            {error && (
              <div style={{
                padding: '8px 12px', background: 'var(--error-bg)', color: 'var(--error-text)',
                borderRadius: 8, fontSize: '0.85rem', marginBottom: '1rem',
              }}>
                {error}
              </div>
            )}

            <label style={{ display: 'block', marginBottom: '1rem' }}>
              <span style={{ fontSize: '0.85rem', color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>
                {t('channels_type')}
              </span>
              <select
                value={createForm.channel_type}
                onChange={e => setCreateForm(f => ({ ...f, channel_type: e.target.value, config: {} }))}
                style={{
                  width: '100%', padding: '8px 12px', borderRadius: 8,
                  border: '1px solid var(--border)', background: 'var(--bg-input)',
                  color: 'var(--text)', fontSize: '0.9rem',
                }}
              >
                <option value="">-- Select --</option>
                {channelTypes.length > 0
                  ? channelTypes.map(ct => (
                      <option key={ct.type} value={ct.type}>{ct.label || ct.type}</option>
                    ))
                  : ALL_CHANNEL_TYPES.map(group => (
                      <optgroup key={group.group} label={group.group}>
                        {group.items.map(ch => (
                          <option key={ch.value} value={ch.value}>{ch.label}</option>
                        ))}
                      </optgroup>
                    ))
                }
              </select>
            </label>

            <label style={{ display: 'block', marginBottom: '1rem' }}>
              <span style={{ fontSize: '0.85rem', color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>
                {t('channels_name')}
              </span>
              <input
                value={createForm.name}
                onChange={e => setCreateForm(f => ({ ...f, name: e.target.value }))}
                placeholder="e.g. Support Bot, Notifications"
                style={{
                  width: '100%', padding: '8px 12px', borderRadius: 8,
                  border: '1px solid var(--border)', background: 'var(--bg-input)',
                  color: 'var(--text)', fontSize: '0.9rem', boxSizing: 'border-box',
                }}
              />
            </label>

            {/* Zalo Personal QR flow */}
            {createForm.channel_type === 'zalo_personal' ? (
              <div style={{ marginBottom: '1rem' }}>
                {qrStatus === 'idle' && (
                  <button
                    onClick={startZaloQR}
                    style={{
                      display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 8,
                      width: '100%', padding: '12px 16px', background: 'var(--primary)', color: 'var(--text-on-primary)',
                      border: 'none', borderRadius: 8, cursor: 'pointer', fontSize: '0.9rem', fontWeight: 500,
                    }}
                  >
                    <IconQrcode size={20} /> {t('channels_qr_connect')}
                  </button>
                )}

                {qrStatus === 'loading' && (
                  <div style={{ textAlign: 'center', padding: '2rem 0', color: 'var(--text-light)' }}>
                    {t('loading')}
                  </div>
                )}

                {(qrStatus === 'waiting_scan' || qrStatus === 'waiting_confirm') && qrCodeBase64 && (
                  <div style={{ textAlign: 'center' }}>
                    <div style={{
                      display: 'inline-block', padding: 16, background: 'white', borderRadius: 12,
                      border: '1px solid var(--border)', marginBottom: 12,
                    }}>
                      <img
                        src={`data:image/png;base64,${qrCodeBase64}`}
                        alt="Zalo QR Code"
                        style={{ width: 200, height: 200, display: 'block' }}
                      />
                    </div>
                    <p style={{
                      fontSize: '0.85rem', color: 'var(--text-light)', margin: '0 0 4px',
                      display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 6,
                    }}>
                      {qrStatus === 'waiting_scan' ? t('channels_qr_waiting') : t('channels_qr_confirm')}
                    </p>
                    <p style={{ fontSize: '0.78rem', color: 'var(--text-light)', margin: 0 }}>
                      {t('channels_qr_scan')}
                    </p>
                  </div>
                )}

                {qrStatus === 'success' && (
                  <div style={{
                    textAlign: 'center', padding: '2rem 0', color: 'var(--success-text)',
                    fontSize: '0.9rem', fontWeight: 500,
                  }}>
                    {t('channels_qr_success')}
                  </div>
                )}

                {qrStatus === 'failed' && (
                  <div style={{ textAlign: 'center', padding: '1rem 0' }}>
                    <p style={{ color: 'var(--error-text)', fontSize: '0.85rem', margin: '0 0 12px' }}>
                      {t('channels_qr_failed')}
                    </p>
                    <button
                      onClick={() => { resetQrState(); startZaloQR() }}
                      style={{
                        display: 'inline-flex', alignItems: 'center', gap: 6,
                        padding: '8px 16px', background: 'var(--primary)', color: 'var(--text-on-primary)',
                        border: 'none', borderRadius: 8, cursor: 'pointer', fontSize: '0.85rem',
                      }}
                    >
                      <IconRefresh size={16} /> {t('channels_qr_retry')}
                    </button>
                  </div>
                )}
              </div>
            ) : (
              <>
                {/* Required config fields */}
                {configFields.map(field => (
                  <label key={field} style={{ display: 'block', marginBottom: '1rem' }}>
                    <span style={{ fontSize: '0.85rem', color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>
                      {field.replace(/_/g, ' ')} <span style={{ color: 'var(--danger)' }}>*</span>
                    </span>
                    <input
                      type={field.includes('token') || field.includes('secret') || field.includes('key') || field.includes('password') ? 'password' : 'text'}
                      value={createForm.config[field] || ''}
                      onChange={e => setCreateForm(f => ({ ...f, config: { ...f.config, [field]: e.target.value } }))}
                      placeholder={field}
                      style={{
                        width: '100%', padding: '8px 12px', borderRadius: 8,
                        border: '1px solid var(--border)', background: 'var(--bg-input)',
                        color: 'var(--text)', fontSize: '0.9rem', boxSizing: 'border-box',
                      }}
                    />
                  </label>
                ))}

                {/* Optional config fields */}
                {optionalFields.length > 0 && (
                  <details style={{ marginBottom: '1rem' }}>
                    <summary style={{ fontSize: '0.85rem', color: 'var(--text-light)', cursor: 'pointer', marginBottom: 8 }}>
                      Optional settings ({optionalFields.length})
                    </summary>
                    {optionalFields.map(field => (
                      <label key={field} style={{ display: 'block', marginBottom: '0.75rem' }}>
                        <span style={{ fontSize: '0.85rem', color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>
                          {field.replace(/_/g, ' ')}
                        </span>
                        <input
                          type={field.includes('token') || field.includes('secret') || field.includes('key') || field.includes('password') ? 'password' : 'text'}
                          value={createForm.config[field] || ''}
                          onChange={e => setCreateForm(f => ({ ...f, config: { ...f.config, [field]: e.target.value } }))}
                          placeholder={field}
                          style={{
                            width: '100%', padding: '8px 12px', borderRadius: 8,
                            border: '1px solid var(--border)', background: 'var(--bg-input)',
                            color: 'var(--text)', fontSize: '0.9rem', boxSizing: 'border-box',
                          }}
                        />
                      </label>
                    ))}
                  </details>
                )}
              </>
            )}

            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: '1.5rem' }}>
              <button
                onClick={() => { setShowCreate(false); setError(null); resetQrState() }}
                style={{
                  padding: '8px 16px', background: 'var(--bg)', border: '1px solid var(--border)',
                  borderRadius: 8, cursor: 'pointer', color: 'var(--text)', fontSize: '0.85rem',
                }}
              >
                {t('cancel')}
              </button>
              {createForm.channel_type !== 'zalo_personal' && (
                <button
                  onClick={handleCreate}
                  disabled={saving || !createForm.channel_type || !createForm.name}
                  style={{
                    padding: '8px 16px', background: 'var(--primary)', color: 'var(--text-on-primary)',
                    border: 'none', borderRadius: 8, cursor: 'pointer', fontSize: '0.85rem',
                    opacity: saving || !createForm.channel_type || !createForm.name ? 0.5 : 1,
                  }}
                >
                  {saving ? t('loading') : t('save')}
                </button>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
