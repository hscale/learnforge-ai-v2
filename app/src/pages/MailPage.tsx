import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { gql } from '@apollo/client'
import { useQuery, useMutation } from '@apollo/client/react'
import {
  IconInbox,
  IconStar,
  IconSend,
  IconFile,
  IconArchive,
  IconTrash,
  IconMail,
  IconArrowBackUp,
  IconArrowForwardUp,
  IconPencilPlus,
  IconSearch,
  IconX,
  IconUser,
  IconPaperclip,
  IconKeyboard,
} from '@tabler/icons-react'
import { useLocale } from '../hooks/useLocale'
import { useAuth } from '../hooks/useAuth'
import { getValidToken } from '../graphql/client'
import { formatRelativeTimeShort } from '../utils/time'
import { sanitizeEmailHtml } from '../utils/sanitizeHtml'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9090'

const ThreadState = { OPEN: 'OPEN', ARCHIVED: 'ARCHIVED', TRASH: 'TRASH' } as const
const MsgDirection = { INBOUND: 'INBOUND', OUTBOUND: 'OUTBOUND' } as const
const MsgStatus = { DRAFT: 'DRAFT' } as const

type Folder = 'inbox' | 'starred' | 'sent' | 'drafts' | 'archive' | 'trash' | 'templates'

interface ThreadNode {
  id: string
  subject: string | null
  participants: unknown
  lastMessageAt: string | null
  messageCount: number | null
  state: string
  personId: string | null
  companyId: string | null
}

interface MessageNode {
  id: string
  threadId: string
  direction: string
  status: string
  fromAddress: string
  fromName: string | null
  toAddresses: unknown
  ccAddresses: unknown
  subject: string | null
  bodyText: string | null
  bodyHtml: string | null
  snippet: string | null
  receivedAt: string | null
  sentAt: string | null
  isRead: boolean
  isStarred: boolean
  ingestWarning: string | null
}

const LIST_THREADS = gql`
  query MailListThreads {
    emailThreads(orderBy: { lastMessageAt: DescNullsLast }, first: 200) {
      edges {
        node {
          id
          subject
          participants
          lastMessageAt
          messageCount
          state
          personId
          companyId
        }
      }
      totalCount
    }
  }
`

const LIST_THREAD_MESSAGES = gql`
  query MailListThreadMessages($threadId: UUID!) {
    emailMessages(
      filter: { threadId: { eq: $threadId } }
      orderBy: { receivedAt: AscNullsLast }
      first: 200
    ) {
      edges {
        node {
          id
          threadId
          direction
          status
          fromAddress
          fromName
          toAddresses
          ccAddresses
          subject
          bodyText
          bodyHtml
          snippet
          receivedAt
          sentAt
          isRead
          isStarred
          ingestWarning
        }
      }
    }
  }
`

const UPDATE_THREAD_STATE = gql`
  mutation UpdateMailThread($id: UUID!, $state: String!) {
    updateOneEmailThread(id: $id, input: { state: $state }) {
      id
      state
    }
  }
`

const MARK_MESSAGE = gql`
  mutation MailMarkMessage($id: UUID!, $isRead: Boolean, $isStarred: Boolean) {
    updateOneEmailMessage(id: $id, input: { isRead: $isRead, isStarred: $isStarred }) {
      id
      isRead
      isStarred
    }
  }
`

const CREATE_DRAFT = gql`
  mutation MailCreateDraft(
    $threadId: UUID
    $inReplyTo: String
    $fromAddress: String!
    $toAddresses: JSON
    $subject: String
    $bodyText: String
    $bodyHtml: String
  ) {
    createOneEmailMessage(
      input: {
        threadId: $threadId
        inReplyTo: $inReplyTo
        direction: "OUTBOUND"
        status: "DRAFT"
        fromAddress: $fromAddress
        toAddresses: $toAddresses
        subject: $subject
        bodyText: $bodyText
        bodyHtml: $bodyHtml
        isRead: true
        isStarred: false
      }
    ) {
      id
    }
  }
`

function participantLabel(t: ThreadNode): string {
  if (!t.participants) return ''
  try {
    const arr = Array.isArray(t.participants) ? t.participants : []
    return arr.map((p: any) => p?.name || p?.address || '').filter(Boolean).join(', ')
  } catch {
    return ''
  }
}

interface ComposerState {
  open: boolean
  mode: 'new' | 'reply' | 'replyAll' | 'forward'
  threadId?: string
  inReplyTo?: string
  to: string
  cc: string
  bcc: string
  subject: string
  body: string
}

const emptyComposer: ComposerState = {
  open: false,
  mode: 'new',
  to: '',
  cc: '',
  bcc: '',
  subject: '',
  body: '',
}

export default function MailPage() {
  const { folder = 'inbox', threadId } = useParams<{ folder?: Folder; threadId?: string }>()
  const navigate = useNavigate()
  const { t } = useLocale()
  const { user } = useAuth()
  const [composer, setComposer] = useState<ComposerState>(emptyComposer)
  const [searchQuery, setSearchQuery] = useState('')
  const [showShortcuts, setShowShortcuts] = useState(false)
  const searchInputRef = useRef<HTMLInputElement>(null)

  const threadsResult = useQuery<{ emailThreads: { edges: { node: ThreadNode }[]; totalCount: number } }>(
    LIST_THREADS,
    { errorPolicy: 'all' },
  )
  const moduleMissing = !!threadsResult.error && /emailThreads/.test(threadsResult.error.message || '')

  const threads = useMemo(() => {
    const edges = threadsResult.data?.emailThreads?.edges ?? []
    const active = folder as Folder
    return edges
      .map((e) => e.node)
      .filter((th) => filterByFolder(th, active))
      .filter((th) => !searchQuery || matchesSearch(th, searchQuery))
  }, [threadsResult.data, folder, searchQuery])

  const messagesResult = useQuery<{ emailMessages: { edges: { node: MessageNode }[] } }>(
    LIST_THREAD_MESSAGES,
    {
      variables: { threadId },
      skip: !threadId || moduleMissing,
      errorPolicy: 'all',
    },
  )

  const messages = useMemo(
    () => messagesResult.data?.emailMessages?.edges?.map((e) => e.node) ?? [],
    [messagesResult.data],
  )
  const currentThread = useMemo(
    () => threads.find((th) => th.id === threadId) ?? null,
    [threads, threadId],
  )

  const [updateThreadState] = useMutation(UPDATE_THREAD_STATE)
  const [markMessage] = useMutation(MARK_MESSAGE)
  const [createDraft] = useMutation(CREATE_DRAFT)

  const openThread = useCallback(
    (id: string) => {
      navigate(`/mail/${folder}/${id}`)
    },
    [navigate, folder],
  )

  const openComposerNew = useCallback(() => {
    setComposer({ ...emptyComposer, open: true, mode: 'new' })
  }, [])

  const openComposerReply = useCallback(
    (all: boolean) => {
      if (!currentThread || messages.length === 0) return
      const last = messages[messages.length - 1]
      const self = (user?.email || '').toLowerCase()
      const toList = [last.fromAddress].filter((a) => a && a.toLowerCase() !== self)
      let ccList: string[] = []
      if (all) {
        ccList = [
          ...(Array.isArray(last.toAddresses) ? (last.toAddresses as string[]) : []),
          ...(Array.isArray(last.ccAddresses) ? (last.ccAddresses as string[]) : []),
        ].filter((a) => a && a.toLowerCase() !== self && a !== last.fromAddress)
      }
      const quoted = last.bodyText
        ? `\n\n> On ${last.receivedAt}, ${last.fromName || last.fromAddress} wrote:\n> ${last.bodyText.replace(/\n/g, '\n> ')}`
        : ''
      setComposer({
        open: true,
        mode: all ? 'replyAll' : 'reply',
        threadId: currentThread.id,
        inReplyTo: last.id,
        to: toList.join(', '),
        cc: ccList.join(', '),
        bcc: '',
        subject: (currentThread.subject || '').startsWith('Re:') ? currentThread.subject || '' : `Re: ${currentThread.subject || ''}`,
        body: quoted,
      })
    },
    [currentThread, messages, user],
  )

  const openComposerForward = useCallback(() => {
    if (!currentThread || messages.length === 0) return
    const last = messages[messages.length - 1]
    const quoted = last.bodyText
      ? `\n\n---------- Forwarded message ---------\nFrom: ${last.fromName || last.fromAddress} <${last.fromAddress}>\nSubject: ${last.subject || ''}\n\n${last.bodyText}`
      : ''
    setComposer({
      open: true,
      mode: 'forward',
      threadId: undefined,
      inReplyTo: undefined,
      to: '',
      cc: '',
      bcc: '',
      subject: (currentThread.subject || '').startsWith('Fwd:') ? currentThread.subject || '' : `Fwd: ${currentThread.subject || ''}`,
      body: quoted,
    })
  }, [currentThread, messages])

  const moveThreadTo = useCallback(
    (state: 'ARCHIVED' | 'TRASH') => {
      if (!currentThread) return
      updateThreadState({ variables: { id: currentThread.id, state } }).then(() => {
        navigate(`/mail/${folder}`)
      })
    },
    [currentThread, updateThreadState, navigate, folder],
  )
  const archiveCurrent = useCallback(() => moveThreadTo(ThreadState.ARCHIVED), [moveThreadTo])
  const trashCurrent = useCallback(() => moveThreadTo(ThreadState.TRASH), [moveThreadTo])

  const starLastMessage = useCallback(() => {
    if (!messages.length) return
    const last = messages[messages.length - 1]
    markMessage({ variables: { id: last.id, isStarred: !last.isStarred } })
  }, [messages, markMessage])

  const navigateNextPrev = useCallback(
    (direction: 1 | -1) => {
      if (threads.length === 0 || !threadId) return
      const idx = threads.findIndex((th) => th.id === threadId)
      if (idx < 0) return
      const next = Math.min(Math.max(idx + direction, 0), threads.length - 1)
      openThread(threads[next].id)
    },
    [threads, threadId, openThread],
  )

  useEffect(() => {
    function handler(e: KeyboardEvent) {
      const target = e.target as HTMLElement | null
      if (
        target &&
        (target.tagName === 'INPUT' ||
          target.tagName === 'TEXTAREA' ||
          target.getAttribute('contenteditable') === 'true' ||
          target.closest('[data-mail-ignore-shortcuts]'))
      ) {
        return
      }
      switch (e.key) {
        case 'j':
          e.preventDefault()
          navigateNextPrev(1)
          break
        case 'k':
          e.preventDefault()
          navigateNextPrev(-1)
          break
        case 'r':
          e.preventDefault()
          openComposerReply(false)
          break
        case 'a':
          e.preventDefault()
          openComposerReply(true)
          break
        case 'f':
          e.preventDefault()
          openComposerForward()
          break
        case 'e':
          e.preventDefault()
          archiveCurrent()
          break
        case '#':
          e.preventDefault()
          trashCurrent()
          break
        case 's':
          e.preventDefault()
          starLastMessage()
          break
        case '/':
          e.preventDefault()
          searchInputRef.current?.focus()
          break
        case 'c':
          e.preventDefault()
          openComposerNew()
          break
        case '?':
          e.preventDefault()
          setShowShortcuts(true)
          break
        case 'Escape':
          setShowShortcuts(false)
          break
      }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [navigateNextPrev, openComposerReply, openComposerForward, archiveCurrent, trashCurrent, starLastMessage, openComposerNew])

  const sendComposer = useCallback(async () => {
    const toList = composer.to
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean)
    if (toList.length === 0) return
    const draftResult = await createDraft({
      variables: {
        threadId: composer.threadId,
        inReplyTo: composer.inReplyTo,
        fromAddress: user?.email ?? '',
        toAddresses: toList,
        subject: composer.subject,
        bodyText: composer.body,
        bodyHtml: sanitizeEmailHtml(composer.body.replace(/\n/g, '<br />')),
      },
    })
    const draftId = (draftResult.data as any)?.createOneEmailMessage?.id
    if (!draftId) {
      setComposer(emptyComposer)
      return
    }
    const token = await getValidToken()
    await fetch(`${API_URL}/mail/send`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ messageId: draftId }),
    })
    setComposer(emptyComposer)
  }, [composer, createDraft, user])

  if (moduleMissing) {
    return (
      <div className="empty-state">
        <IconMail size={48} style={{ opacity: 0.4 }} />
        <div className="empty-state-title">{t('mail_not_installed')}</div>
        <div className="empty-state-subtitle">{t('mail_not_installed_hint')}</div>
      </div>
    )
  }

  return (
    <div
      style={{
        display: 'flex',
        height: 'calc(100vh - 64px)',
        background: 'var(--bg)',
        color: 'var(--text)',
      }}
    >
      {/* Folder rail */}
      <aside
        style={{
          width: 200,
          flexShrink: 0,
          borderRight: '1px solid var(--border)',
          background: 'var(--bg-sidebar)',
          display: 'flex',
          flexDirection: 'column',
          padding: '12px 0',
        }}
      >
        <button
          onClick={openComposerNew}
          style={{
            margin: '0 12px 16px',
            padding: '10px 14px',
            background: 'var(--primary)',
            color: 'var(--text-on-primary, #fff)',
            border: 'none',
            borderRadius: 6,
            cursor: 'pointer',
            display: 'flex',
            alignItems: 'center',
            gap: 8,
            fontSize: 13,
            fontWeight: 600,
          }}
        >
          <IconPencilPlus size={16} />
          {t('compose')}
        </button>
        <FolderButton icon={<IconInbox size={16} />} label={t('inbox')} active={folder === 'inbox'} onClick={() => navigate('/mail/inbox')} />
        <FolderButton icon={<IconStar size={16} />} label={t('starred')} active={folder === 'starred'} onClick={() => navigate('/mail/starred')} />
        <FolderButton icon={<IconSend size={16} />} label={t('sent')} active={folder === 'sent'} onClick={() => navigate('/mail/sent')} />
        <FolderButton icon={<IconFile size={16} />} label={t('drafts')} active={folder === 'drafts'} onClick={() => navigate('/mail/drafts')} />
        <FolderButton icon={<IconArchive size={16} />} label={t('archive')} active={folder === 'archive'} onClick={() => navigate('/mail/archive')} />
        <FolderButton icon={<IconTrash size={16} />} label={t('trash')} active={folder === 'trash'} onClick={() => navigate('/mail/trash')} />
        <div style={{ flex: 1 }} />
        <button
          onClick={() => setShowShortcuts(true)}
          style={{
            margin: '0 12px',
            padding: '6px 10px',
            background: 'transparent',
            color: 'var(--text-light)',
            border: '1px solid var(--border)',
            borderRadius: 6,
            cursor: 'pointer',
            display: 'flex',
            alignItems: 'center',
            gap: 6,
            fontSize: 11,
          }}
        >
          <IconKeyboard size={14} />
          {t('shortcut_help')}
        </button>
      </aside>

      {/* Thread list */}
      <section
        style={{
          width: 380,
          flexShrink: 0,
          borderRight: '1px solid var(--border)',
          display: 'flex',
          flexDirection: 'column',
          background: 'var(--bg-card)',
        }}
      >
        <div
          style={{
            padding: '12px 16px',
            borderBottom: '1px solid var(--border)',
            display: 'flex',
            alignItems: 'center',
            gap: 8,
          }}
        >
          <IconSearch size={14} style={{ color: 'var(--text-light)', flexShrink: 0 }} />
          <input
            ref={searchInputRef}
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder={t('search_placeholder')}
            style={{
              flex: 1,
              background: 'transparent',
              border: 'none',
              outline: 'none',
              color: 'var(--text)',
              fontSize: 13,
            }}
          />
          {searchQuery && (
            <button
              onClick={() => setSearchQuery('')}
              style={{ background: 'transparent', border: 'none', cursor: 'pointer', color: 'var(--text-light)' }}
            >
              <IconX size={14} />
            </button>
          )}
        </div>
        <div style={{ flex: 1, overflowY: 'auto' }}>
          {threadsResult.loading && !threadsResult.data && (
            <div style={{ padding: 24, color: 'var(--text-light)', fontSize: 12 }}>{t('loading')}</div>
          )}
          {!threadsResult.loading && threads.length === 0 && (
            <div
              style={{
                padding: '48px 24px',
                textAlign: 'center',
                color: 'var(--text-light)',
                fontSize: 13,
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                gap: 12,
              }}
            >
              <IconMail size={32} style={{ opacity: 0.4 }} />
              {t('empty_inbox')}
            </div>
          )}
          {threads.map((th) => (
            <div
              key={th.id}
              onClick={() => openThread(th.id)}
              data-selected={th.id === threadId}
              style={{
                padding: '12px 16px',
                borderBottom: '1px solid var(--border)',
                cursor: 'pointer',
                background: th.id === threadId ? 'var(--primary-light)' : 'transparent',
                borderLeft: th.id === threadId ? '3px solid var(--primary)' : '3px solid transparent',
              }}
            >
              <div
                style={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'baseline',
                  gap: 8,
                  marginBottom: 4,
                }}
              >
                <div
                  style={{
                    fontWeight: 600,
                    fontSize: 13,
                    color: 'var(--text-heading)',
                    overflow: 'hidden',
                    textOverflow: 'ellipsis',
                    whiteSpace: 'nowrap',
                    flex: 1,
                  }}
                >
                  {participantLabel(th) || t('no_sender') || '—'}
                </div>
                <div style={{ fontSize: 11, color: 'var(--text-light)', flexShrink: 0 }}>
                  {formatRelativeTimeShort(th.lastMessageAt)}
                </div>
              </div>
              <div
                style={{
                  fontSize: 12,
                  color: 'var(--text)',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                {th.subject || t('no_subject')}
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Thread viewer */}
      <section style={{ flex: 1, display: 'flex', flexDirection: 'column', background: 'var(--bg)' }}>
        {!threadId && (
          <div
            style={{
              flex: 1,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              flexDirection: 'column',
              gap: 16,
              color: 'var(--text-light)',
              fontSize: 14,
            }}
          >
            <IconMail size={48} style={{ opacity: 0.3 }} />
            {t('empty_thread')}
          </div>
        )}
        {threadId && currentThread && (
          <>
            <div
              style={{
                padding: '16px 24px',
                borderBottom: '1px solid var(--border)',
                display: 'flex',
                alignItems: 'center',
                gap: 12,
              }}
            >
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 18, fontWeight: 600, color: 'var(--text-heading)' }}>
                  {currentThread.subject || t('no_subject')}
                </div>
                <div style={{ fontSize: 12, color: 'var(--text-light)', marginTop: 4 }}>
                  {messages.length} {t('messages')}
                </div>
              </div>
              <ToolbarButton icon={<IconArrowBackUp size={16} />} label={t('reply')} onClick={() => openComposerReply(false)} />
              <ToolbarButton icon={<IconArrowForwardUp size={16} />} label={t('forward')} onClick={openComposerForward} />
              <ToolbarButton icon={<IconArchive size={16} />} label={t('archive_action')} onClick={archiveCurrent} />
              <ToolbarButton icon={<IconTrash size={16} />} label={t('delete')} onClick={trashCurrent} />
            </div>
            <div style={{ flex: 1, overflowY: 'auto', padding: '24px' }}>
              {messages.map((m) => (
                <MessageView key={m.id} message={m} />
              ))}
            </div>
          </>
        )}
      </section>

      {/* Composer modal */}
      {composer.open && (
        <div
          data-mail-ignore-shortcuts
          style={{
            position: 'fixed',
            bottom: 24,
            right: 24,
            width: 600,
            maxHeight: 'calc(100vh - 120px)',
            background: 'var(--bg-card)',
            border: '1px solid var(--border)',
            borderRadius: 8,
            boxShadow: 'var(--shadow-lg)',
            display: 'flex',
            flexDirection: 'column',
            zIndex: 50,
          }}
        >
          <div
            style={{
              padding: '12px 16px',
              borderBottom: '1px solid var(--border)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              background: 'var(--bg-sidebar)',
              borderRadius: '8px 8px 0 0',
            }}
          >
            <div style={{ fontWeight: 600, fontSize: 13, color: 'var(--text-heading)' }}>
              {composer.mode === 'reply'
                ? t('reply')
                : composer.mode === 'replyAll'
                ? t('reply_all')
                : composer.mode === 'forward'
                ? t('forward')
                : t('compose')}
            </div>
            <button
              onClick={() => setComposer(emptyComposer)}
              style={{ background: 'transparent', border: 'none', cursor: 'pointer', color: 'var(--text-light)' }}
            >
              <IconX size={16} />
            </button>
          </div>
          <div style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 10 }}>
            <LabelField label={t('to')}>
              <input
                value={composer.to}
                onChange={(e) => setComposer({ ...composer, to: e.target.value })}
                style={composerInputStyle}
              />
            </LabelField>
            <LabelField label={t('cc')}>
              <input
                value={composer.cc}
                onChange={(e) => setComposer({ ...composer, cc: e.target.value })}
                style={composerInputStyle}
              />
            </LabelField>
            <LabelField label={t('subject')}>
              <input
                value={composer.subject}
                onChange={(e) => setComposer({ ...composer, subject: e.target.value })}
                style={composerInputStyle}
              />
            </LabelField>
            <textarea
              value={composer.body}
              onChange={(e) => setComposer({ ...composer, body: e.target.value })}
              rows={12}
              placeholder={t('body')}
              style={{
                ...composerInputStyle,
                resize: 'vertical',
                fontFamily: 'inherit',
              }}
            />
            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
              <button
                onClick={() => setComposer(emptyComposer)}
                style={{
                  padding: '8px 14px',
                  background: 'transparent',
                  color: 'var(--text)',
                  border: '1px solid var(--border)',
                  borderRadius: 6,
                  cursor: 'pointer',
                  fontSize: 13,
                }}
              >
                {t('discard')}
              </button>
              <button
                onClick={sendComposer}
                style={{
                  padding: '8px 14px',
                  background: 'var(--primary)',
                  color: 'var(--text-on-primary, #fff)',
                  border: 'none',
                  borderRadius: 6,
                  cursor: 'pointer',
                  fontSize: 13,
                  fontWeight: 600,
                  display: 'flex',
                  alignItems: 'center',
                  gap: 6,
                }}
              >
                <IconSend size={14} />
                {t('send')}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Shortcut help overlay */}
      {showShortcuts && (
        <div
          onClick={() => setShowShortcuts(false)}
          style={{
            position: 'fixed',
            inset: 0,
            background: 'var(--overlay, rgba(0,0,0,0.4))',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            zIndex: 100,
          }}
        >
          <div
            onClick={(e) => e.stopPropagation()}
            style={{
              background: 'var(--bg-card)',
              border: '1px solid var(--border)',
              borderRadius: 8,
              padding: 24,
              minWidth: 360,
              maxWidth: 480,
            }}
          >
            <div style={{ fontSize: 16, fontWeight: 600, marginBottom: 16, color: 'var(--text-heading)' }}>
              {t('shortcut_help')}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: 'auto 1fr', gap: '8px 16px', fontSize: 13 }}>
              <kbd className="command-kbd">j / k</kbd>
              <div>{t('shortcut_next_prev')}</div>
              <kbd className="command-kbd">r</kbd>
              <div>{t('reply')}</div>
              <kbd className="command-kbd">a</kbd>
              <div>{t('shortcut_reply_all')}</div>
              <kbd className="command-kbd">f</kbd>
              <div>{t('forward')}</div>
              <kbd className="command-kbd">e</kbd>
              <div>{t('shortcut_archive')}</div>
              <kbd className="command-kbd">#</kbd>
              <div>{t('shortcut_delete')}</div>
              <kbd className="command-kbd">s</kbd>
              <div>{t('shortcut_star')}</div>
              <kbd className="command-kbd">c</kbd>
              <div>{t('shortcut_compose')}</div>
              <kbd className="command-kbd">/</kbd>
              <div>{t('shortcut_search')}</div>
              <kbd className="command-kbd">?</kbd>
              <div>{t('shortcut_help_entry')}</div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

function filterByFolder(th: ThreadNode, folder: Folder): boolean {
  switch (folder) {
    case 'archive':
      return th.state === ThreadState.ARCHIVED
    case 'trash':
      return th.state === ThreadState.TRASH
    case 'drafts':
    case 'sent':
      // These folders need server-side filtering on email_message.direction /
      // status — the thread-level state does not carry enough information.
      // Until that lands, show an empty state rather than the inbox contents.
      return false
    case 'inbox':
    case 'starred':
    default:
      return th.state === ThreadState.OPEN || th.state == null
  }
}

function matchesSearch(th: ThreadNode, q: string): boolean {
  const needle = q.toLowerCase()
  if (th.subject && th.subject.toLowerCase().includes(needle)) return true
  const parts = participantLabel(th).toLowerCase()
  return parts.includes(needle)
}

function FolderButton({
  icon,
  label,
  active,
  onClick,
}: {
  icon: React.ReactNode
  label: string
  active: boolean
  onClick: () => void
}) {
  return (
    <button
      onClick={onClick}
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 10,
        padding: '8px 16px',
        background: active ? 'var(--primary-light)' : 'transparent',
        color: active ? 'var(--primary)' : 'var(--text)',
        border: 'none',
        borderLeft: active ? '3px solid var(--primary)' : '3px solid transparent',
        fontSize: 13,
        cursor: 'pointer',
        textAlign: 'left',
        fontWeight: active ? 600 : 400,
      }}
    >
      {icon}
      {label}
    </button>
  )
}

function ToolbarButton({ icon, label, onClick }: { icon: React.ReactNode; label: string; onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      title={label}
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 6,
        padding: '6px 10px',
        background: 'transparent',
        color: 'var(--text)',
        border: '1px solid var(--border)',
        borderRadius: 6,
        cursor: 'pointer',
        fontSize: 12,
      }}
    >
      {icon}
      {label}
    </button>
  )
}

function MessageView({ message }: { message: MessageNode }) {
  const sanitized = useMemo(
    () => (message.bodyHtml ? sanitizeEmailHtml(message.bodyHtml) : null),
    [message.bodyHtml],
  )

  return (
    <div
      style={{
        background: 'var(--bg-card)',
        border: '1px solid var(--border)',
        borderRadius: 8,
        padding: 20,
        marginBottom: 16,
      }}
    >
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 12 }}>
        <div
          style={{
            width: 36,
            height: 36,
            borderRadius: '50%',
            background: 'var(--primary-light)',
            color: 'var(--primary)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <IconUser size={18} />
        </div>
        <div style={{ flex: 1 }}>
          <div style={{ fontSize: 13, fontWeight: 600, color: 'var(--text-heading)' }}>
            {message.fromName || message.fromAddress}
          </div>
          <div style={{ fontSize: 11, color: 'var(--text-light)' }}>
            {message.fromAddress} · {formatRelativeTimeShort(message.receivedAt || message.sentAt)}
          </div>
        </div>
        {message.ingestWarning && (
          <div
            style={{
              fontSize: 11,
              padding: '2px 8px',
              background: 'var(--warning-bg)',
              color: 'var(--warning-text)',
              borderRadius: 4,
            }}
          >
            <IconPaperclip size={12} style={{ verticalAlign: 'middle', marginRight: 4 }} />
            {message.ingestWarning}
          </div>
        )}
      </div>
      {sanitized ? (
        <div
          style={{ fontSize: 14, lineHeight: 1.6, color: 'var(--text)' }}
            // Double-pass sanitized: bluemonday on store, sanitizeEmailHtml on render.
          dangerouslySetInnerHTML={{ __html: sanitized }}
        />
      ) : (
        <div
          style={{
            fontSize: 14,
            lineHeight: 1.6,
            color: 'var(--text)',
            whiteSpace: 'pre-wrap',
          }}
        >
          {message.bodyText}
        </div>
      )}
    </div>
  )
}

function LabelField({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
      <div style={{ width: 60, fontSize: 12, color: 'var(--text-light)', flexShrink: 0 }}>{label}</div>
      <div style={{ flex: 1 }}>{children}</div>
    </div>
  )
}

const composerInputStyle: React.CSSProperties = {
  width: '100%',
  padding: '8px 10px',
  background: 'var(--bg-input)',
  color: 'var(--text)',
  border: '1px solid var(--border)',
  borderRadius: 6,
  fontSize: 13,
  outline: 'none',
}

