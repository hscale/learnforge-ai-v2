import { useCallback, useEffect, useState } from 'react'
import { gql } from '@apollo/client'
import { useQuery, useMutation } from '@apollo/client/react'
import { IconMail, IconPlus, IconTrash } from '@tabler/icons-react'
import { useAuth } from '../hooks/useAuth'
import { useLocale } from '../hooks/useLocale'
import { getValidToken } from '../graphql/client'

const LIST_ACCOUNTS = gql`
  query ListEmailAccounts($ownerId: UUID!) {
    emailAccounts(filter: { ownerId: { eq: $ownerId } }, first: 50) {
      edges {
        node {
          id
          displayName
          emailAddress
          channelInstanceId
          signature
          ingestEnabled
        }
      }
    }
  }
`

const CREATE_ACCOUNT = gql`
  mutation CreateEmailAccount(
    $ownerId: UUID!
    $channelInstanceId: String!
    $displayName: String!
    $emailAddress: String!
    $signature: String
    $ingestEnabled: Boolean!
  ) {
    createOneEmailAccount(
      input: {
        ownerId: $ownerId
        channelInstanceId: $channelInstanceId
        displayName: $displayName
        emailAddress: $emailAddress
        signature: $signature
        ingestEnabled: $ingestEnabled
      }
    ) {
      id
    }
  }
`

const UPDATE_ACCOUNT = gql`
  mutation UpdateEmailAccount($id: UUID!, $ingestEnabled: Boolean!) {
    updateOneEmailAccount(id: $id, input: { ingestEnabled: $ingestEnabled }) {
      id
      ingestEnabled
    }
  }
`

const DELETE_ACCOUNT = gql`
  mutation DeleteEmailAccount($id: UUID!) {
    deleteOneEmailAccount(id: $id)
  }
`

interface AccountNode {
  id: string
  displayName: string
  emailAddress: string
  channelInstanceId: string
  signature: string | null
  ingestEnabled: boolean
}

interface ChannelInstance {
  id: string
  channel_type: string
  name: string
}

export default function SettingsEmailAccountsPage() {
  const { t } = useLocale()
  const { user } = useAuth()
  const [channels, setChannels] = useState<ChannelInstance[]>([])
  const [showCreate, setShowCreate] = useState(false)
  const [form, setForm] = useState({
    channelInstanceId: '',
    displayName: '',
    emailAddress: '',
    signature: '',
  })
  const [error, setError] = useState<string | null>(null)
  const [moduleMissing, setModuleMissing] = useState(false)

  const ownerId = user?.id

  const accountsResult = useQuery<{ emailAccounts: { edges: { node: AccountNode }[] } }>(
    LIST_ACCOUNTS,
    {
      variables: { ownerId },
      skip: !ownerId,
      errorPolicy: 'all',
      fetchPolicy: 'cache-and-network',
    },
  )

  useEffect(() => {
    if (accountsResult.error && /emailAccounts/.test(accountsResult.error.message || '')) {
      setModuleMissing(true)
    }
  }, [accountsResult.error])

  const [createAccount, createState] = useMutation(CREATE_ACCOUNT)
  const [updateAccount] = useMutation(UPDATE_ACCOUNT)
  const [deleteAccount] = useMutation(DELETE_ACCOUNT)

  const fetchChannels = useCallback(async () => {
    try {
      const token = await getValidToken()
      const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'
      const res = await fetch(`${API_URL}/metadata`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({
          query: '{ channels { id channel_type name } }',
        }),
      })
      const json = await res.json()
      const list = (json?.data || []).filter(
        (c: ChannelInstance) => c.channel_type === 'email' || c.channel_type === 'email_channel' || c.channel_type === 'gmail_push',
      )
      setChannels(list)
    } catch (e) {
      console.error('fetch channels:', e)
    }
  }, [])

  useEffect(() => { fetchChannels() }, [fetchChannels])

  const handleCreate = useCallback(async () => {
    setError(null)
    if (!ownerId || !form.channelInstanceId || !form.displayName || !form.emailAddress) {
      setError(t('email_account_required_fields'))
      return
    }
    try {
      await createAccount({
        variables: {
          ownerId,
          channelInstanceId: form.channelInstanceId,
          displayName: form.displayName,
          emailAddress: form.emailAddress,
          signature: form.signature || null,
          ingestEnabled: true,
        },
      })
      setShowCreate(false)
      setForm({ channelInstanceId: '', displayName: '', emailAddress: '', signature: '' })
      accountsResult.refetch()
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'error')
    }
  }, [createAccount, form, ownerId, accountsResult, t])

  const toggleIngest = useCallback(
    (account: AccountNode) => {
      updateAccount({
        variables: { id: account.id, ingestEnabled: !account.ingestEnabled },
      })
    },
    [updateAccount],
  )

  const handleDelete = useCallback(
    async (id: string) => {
      await deleteAccount({ variables: { id } })
      accountsResult.refetch()
    },
    [deleteAccount, accountsResult],
  )

  if (moduleMissing) {
    return (
      <div className="empty-state">
        <IconMail size={48} style={{ opacity: 0.4 }} />
        <div className="empty-state-title">{t('mail_not_installed')}</div>
        <div className="empty-state-subtitle">{t('mail_not_installed_hint')}</div>
      </div>
    )
  }

  const accounts = accountsResult.data?.emailAccounts?.edges?.map((e) => e.node) ?? []

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', marginBottom: 16 }}>
        <h2 style={{ fontSize: 20, fontWeight: 600, color: 'var(--text-heading)', flex: 1 }}>
          {t('email_accounts_title')}
        </h2>
        <button
          onClick={() => setShowCreate(true)}
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 6,
            padding: '8px 14px',
            background: 'var(--primary)',
            color: 'var(--text-on-primary, #fff)',
            border: 'none',
            borderRadius: 6,
            fontSize: 13,
            fontWeight: 600,
            cursor: 'pointer',
          }}
        >
          <IconPlus size={14} />
          {t('add_account')}
        </button>
      </div>

      <p style={{ color: 'var(--text-light)', fontSize: 13, marginBottom: 20 }}>
        {t('email_accounts_desc')}
      </p>

      {accounts.length === 0 && !accountsResult.loading && (
        <div className="empty-state">
          <IconMail size={36} style={{ opacity: 0.4 }} />
          <div className="empty-state-title">{t('no_email_accounts')}</div>
          <div className="empty-state-subtitle">{t('no_email_accounts_hint')}</div>
        </div>
      )}

      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        {accounts.map((acc) => (
          <div
            key={acc.id}
            style={{
              background: 'var(--bg-card)',
              border: '1px solid var(--border)',
              borderRadius: 8,
              padding: 16,
              display: 'flex',
              alignItems: 'center',
              gap: 16,
            }}
          >
            <div
              style={{
                width: 40,
                height: 40,
                borderRadius: '50%',
                background: 'var(--primary-light)',
                color: 'var(--primary)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <IconMail size={20} />
            </div>
            <div style={{ flex: 1 }}>
              <div style={{ fontSize: 14, fontWeight: 600, color: 'var(--text-heading)' }}>
                {acc.displayName}
              </div>
              <div style={{ fontSize: 12, color: 'var(--text-light)' }}>
                {acc.emailAddress}
              </div>
            </div>
            <label style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12, color: 'var(--text)' }}>
              <input
                type="checkbox"
                checked={acc.ingestEnabled}
                onChange={() => toggleIngest(acc)}
              />
              {t('ingest_enabled')}
            </label>
            <button
              onClick={() => handleDelete(acc.id)}
              title={t('delete')}
              style={{
                background: 'transparent',
                border: '1px solid var(--border)',
                borderRadius: 6,
                padding: 8,
                color: 'var(--danger)',
                cursor: 'pointer',
              }}
            >
              <IconTrash size={14} />
            </button>
          </div>
        ))}
      </div>

      {showCreate && (
        <div
          style={{
            position: 'fixed',
            inset: 0,
            background: 'var(--overlay, rgba(0,0,0,0.4))',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            zIndex: 100,
          }}
          onClick={() => setShowCreate(false)}
        >
          <div
            onClick={(e) => e.stopPropagation()}
            style={{
              background: 'var(--bg-card)',
              border: '1px solid var(--border)',
              borderRadius: 8,
              padding: 24,
              minWidth: 420,
              maxWidth: 520,
            }}
          >
            <h3 style={{ fontSize: 16, fontWeight: 600, marginBottom: 16, color: 'var(--text-heading)' }}>
              {t('add_account')}
            </h3>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
              <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12, color: 'var(--text-light)' }}>
                {t('channel')}
                <select
                  value={form.channelInstanceId}
                  onChange={(e) => setForm({ ...form, channelInstanceId: e.target.value })}
                  style={inputStyle}
                >
                  <option value="">{t('pick_channel')}</option>
                  {channels.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name} ({c.channel_type})
                    </option>
                  ))}
                </select>
              </label>
              <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12, color: 'var(--text-light)' }}>
                {t('display_name')}
                <input
                  value={form.displayName}
                  onChange={(e) => setForm({ ...form, displayName: e.target.value })}
                  style={inputStyle}
                />
              </label>
              <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12, color: 'var(--text-light)' }}>
                {t('email')}
                <input
                  type="email"
                  value={form.emailAddress}
                  onChange={(e) => setForm({ ...form, emailAddress: e.target.value })}
                  style={inputStyle}
                />
              </label>
              <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12, color: 'var(--text-light)' }}>
                {t('signature')}
                <textarea
                  rows={3}
                  value={form.signature}
                  onChange={(e) => setForm({ ...form, signature: e.target.value })}
                  style={{ ...inputStyle, resize: 'vertical', fontFamily: 'inherit' }}
                />
              </label>
              {error && (
                <div style={{ fontSize: 12, color: 'var(--error-text)', background: 'var(--error-bg)', padding: 8, borderRadius: 4 }}>
                  {error}
                </div>
              )}
              <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 8 }}>
                <button
                  onClick={() => setShowCreate(false)}
                  style={{
                    padding: '8px 14px',
                    background: 'transparent',
                    color: 'var(--text)',
                    border: '1px solid var(--border)',
                    borderRadius: 6,
                    fontSize: 13,
                    cursor: 'pointer',
                  }}
                >
                  {t('cancel')}
                </button>
                <button
                  onClick={handleCreate}
                  disabled={createState.loading}
                  style={{
                    padding: '8px 14px',
                    background: 'var(--primary)',
                    color: 'var(--text-on-primary, #fff)',
                    border: 'none',
                    borderRadius: 6,
                    fontSize: 13,
                    fontWeight: 600,
                    cursor: createState.loading ? 'wait' : 'pointer',
                  }}
                >
                  {t('save')}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

const inputStyle: React.CSSProperties = {
  padding: '8px 10px',
  background: 'var(--bg-input)',
  color: 'var(--text)',
  border: '1px solid var(--border)',
  borderRadius: 6,
  fontSize: 13,
  outline: 'none',
}
