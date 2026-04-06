import { useState, useEffect, useCallback } from 'react'
import { IconPlus, IconTrash, IconHeartbeat, IconPlugConnected, IconBrandTelegram, IconBrandSlack, IconBrandDiscord, IconMail, IconBrandWhatsapp, IconWebhook, IconMessageCircle } from '@tabler/icons-react'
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

// All supported channel types organized by category — shown when gateway
// doesn't return its own channelTypes list (e.g. file mode or first setup)
const ALL_CHANNEL_TYPES = [
  { group: 'Popular', items: [
    { value: 'telegram', label: 'Telegram' },
    { value: 'slack', label: 'Slack' },
    { value: 'discord', label: 'Discord' },
    { value: 'whatsapp', label: 'WhatsApp Cloud API' },
    { value: 'zalo_oa', label: 'Zalo OA' },
    { value: 'zalo_zns', label: 'Zalo ZNS' },
    { value: 'zalo_personal', label: 'Zalo Personal' },
    { value: 'email_channel', label: 'Email (IMAP/SMTP)' },
  ]},
  { group: 'Asia', items: [
    { value: 'lark', label: 'Lark / Feishu' },
    { value: 'dingtalk', label: 'DingTalk' },
    { value: 'wecom', label: 'WeCom' },
    { value: 'qq', label: 'QQ' },
    { value: 'wati', label: 'Wati' },
    { value: 'mochat', label: 'MoChat' },
    { value: 'linq', label: 'Linq' },
  ]},
  { group: 'Social', items: [
    { value: 'twitter', label: 'Twitter / X' },
    { value: 'bluesky', label: 'Bluesky' },
    { value: 'reddit', label: 'Reddit' },
  ]},
  { group: 'Collaboration', items: [
    { value: 'mattermost', label: 'Mattermost' },
    { value: 'nextcloud_talk', label: 'Nextcloud Talk' },
    { value: 'notion', label: 'Notion' },
    { value: 'matrix', label: 'Matrix / Element' },
  ]},
  { group: 'Messaging', items: [
    { value: 'signal', label: 'Signal' },
    { value: 'imessage', label: 'iMessage' },
    { value: 'whatsapp_web', label: 'WhatsApp Web' },
    { value: 'irc', label: 'IRC' },
  ]},
  { group: 'Integration', items: [
    { value: 'webhook', label: 'Webhook' },
    { value: 'gmail_push', label: 'Gmail Push' },
    { value: 'mqtt', label: 'MQTT' },
    { value: 'nostr', label: 'Nostr' },
  ]},
]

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
        metaFetch('{ channelTypes { type label required_fields } }'),
      ])
      setChannels(chRes?.data || [])
      setChannelTypes(typesRes?.data || [])
    } catch (e) {
      console.error('fetch channels:', e)
    } finally {
      setLoading(false)
    }
  }, [metaFetch])

  useEffect(() => { fetchChannels() }, [fetchChannels])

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

  const selectedType = channelTypes.find(ct => ct.type === createForm.channel_type)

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

            {/* Dynamic config fields based on selected channel type */}
            {selectedType?.required_fields?.map(field => (
              <label key={field} style={{ display: 'block', marginBottom: '1rem' }}>
                <span style={{ fontSize: '0.85rem', color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>
                  {field.replace(/_/g, ' ')}
                </span>
                <input
                  type={field.includes('token') || field.includes('secret') || field.includes('key') ? 'password' : 'text'}
                  value={createForm.config[field] || ''}
                  onChange={e => setCreateForm(f => ({ ...f, config: { ...f.config, [field]: e.target.value } }))}
                  style={{
                    width: '100%', padding: '8px 12px', borderRadius: 8,
                    border: '1px solid var(--border)', background: 'var(--bg-input)',
                    color: 'var(--text)', fontSize: '0.9rem', boxSizing: 'border-box',
                  }}
                />
              </label>
            ))}

            {/* If no required_fields known, show a generic token field */}
            {!selectedType && createForm.channel_type && (
              <label style={{ display: 'block', marginBottom: '1rem' }}>
                <span style={{ fontSize: '0.85rem', color: 'var(--text-light)', display: 'block', marginBottom: 4 }}>
                  Token / API Key
                </span>
                <input
                  type="password"
                  value={createForm.config['token'] || ''}
                  onChange={e => setCreateForm(f => ({ ...f, config: { ...f.config, token: e.target.value } }))}
                  style={{
                    width: '100%', padding: '8px 12px', borderRadius: 8,
                    border: '1px solid var(--border)', background: 'var(--bg-input)',
                    color: 'var(--text)', fontSize: '0.9rem', boxSizing: 'border-box',
                  }}
                />
              </label>
            )}

            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: '1.5rem' }}>
              <button
                onClick={() => { setShowCreate(false); setError(null) }}
                style={{
                  padding: '8px 16px', background: 'var(--bg)', border: '1px solid var(--border)',
                  borderRadius: 8, cursor: 'pointer', color: 'var(--text)', fontSize: '0.85rem',
                }}
              >
                {t('cancel')}
              </button>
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
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
