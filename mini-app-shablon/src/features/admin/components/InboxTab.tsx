import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { ArrowLeft, MessageCircle, Send, UserRound } from 'lucide-react'
import { toUser } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Button, EmptyState, ErrorState, Section, Spinner, Textarea } from '@/shared/ui'
import { cn, formatDate, formatPhone, phoneHref } from '@/shared/utils'
import { useAdminInbox, useInboxReply, useInboxThread } from '../api/admin'
import type { InboxThread } from '../model/types'
import s from './admin.module.css'
import x from './InboxTab.module.css'

const when = (iso: string) => formatDate(iso, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })

/** Botga yozganlar: ro'yxat → suhbat → javob (bot orqali o'sha odamga boradi). */
export function InboxTab() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const inbox = useAdminInbox()
  const [open, setOpen] = useState<number | null>(null)
  const current = inbox.data?.items.find((i) => i.telegram_id === open) ?? null

  if (open !== null && current) {
    return (
      <Thread
        thread={current}
        onBack={() => {
          haptic.impact('light')
          setOpen(null)
        }}
      />
    )
  }

  return (
    <div className={s.stack}>
      <Section icon={MessageCircle} title={t('admin.inbox.title')}>
        <p className={s.total}>{t('admin.inbox.hint')}</p>
        {inbox.data && inbox.data.unread > 0 && <p className={s.total}>{t('admin.inbox.unreadCount', { n: inbox.data.unread })}</p>}
      </Section>
      {inbox.isPending ? (
        <Spinner size={24} />
      ) : inbox.isError ? (
        <ErrorState message={errorText(inbox.error)} onRetry={inbox.refetch} />
      ) : inbox.data.items.length === 0 ? (
        <EmptyState message={t('admin.inbox.empty')} />
      ) : (
        inbox.data.items.map((th) => (
          <button
            key={th.telegram_id}
            type="button"
            className={cn(s.row, x.thread, th.unread > 0 && x.threadUnread)}
            onClick={() => {
              haptic.selection()
              setOpen(th.telegram_id)
            }}
          >
            <div className={s.rowHead}>
              <span className={s.name}>{displayName(th)}</span>
              {th.unread > 0 && <span className={cn(s.badge, s.badgeAccent)}>{th.unread}</span>}
              <span className={x.time}>{when(th.last_at)}</span>
            </div>
            <p className={x.preview}>
              {th.last_direction === 'out' && <span className={x.you}>{t('admin.inbox.you')}: </span>}
              {th.last_text}
            </p>
          </button>
        ))
      )}
    </div>
  )
}

function displayName(th: InboxThread) {
  const name = [th.first_name, th.last_name].filter(Boolean).join(' ') || `ID ${th.telegram_id}`
  const role = th.role === 'driver' ? '🚕 ' : th.role === 'passenger' ? '🙋 ' : ''
  return role + name
}

function Thread({ thread: th, onBack }: { thread: InboxThread; onBack: () => void }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const msgs = useInboxThread(th.telegram_id)
  const reply = useInboxReply()
  const [text, setText] = useState('')
  const endRef = useRef<HTMLDivElement>(null)
  const count = msgs.data?.items.length ?? 0
  useEffect(() => {
    endRef.current?.scrollIntoView({ block: 'end' })
  }, [count])

  const send = () => {
    const body = text.trim()
    if (!body || reply.isPending) return
    reply.mutate(
      { telegramId: th.telegram_id, text: body },
      {
        onSuccess: () => {
          haptic.success()
          setText('')
        },
        onError: (e) => {
          haptic.error()
          void showAlert(errorText(e))
        },
      },
    )
  }

  return (
    <div className={s.stack}>
      <div className={x.head}>
        <button type="button" className={x.back} aria-label={t('common.back')} onClick={onBack}>
          <ArrowLeft size={20} />
        </button>
        <div className={x.who}>
          <span className={s.name}>{displayName(th)}</span>
          <div className={s.meta}>
            {th.username && <span>@{th.username}</span>}
            {th.phone && <a href={phoneHref(th.phone)}>{formatPhone(th.phone)}</a>}
            {th.blocked && <span className={cn(s.badge, s.badgeDanger)}>{t('admin.users.blocked')}</span>}
          </div>
        </div>
        {th.profile_id && (
          <Link to={toUser(th.profile_id)} className={x.back} aria-label={t('profile.title')}>
            <UserRound size={20} />
          </Link>
        )}
      </div>

      {msgs.isPending ? (
        <Spinner size={24} />
      ) : msgs.isError ? (
        <ErrorState message={errorText(msgs.error)} onRetry={msgs.refetch} />
      ) : (
        <div className={x.chat}>
          {msgs.data.items.map((m) => (
            <div key={m.id} className={cn(x.bubble, m.direction === 'out' ? x.out : x.in)}>
              <p className={x.text}>{m.text}</p>
              <span className={x.stamp}>{when(m.created_at)}</span>
            </div>
          ))}
          <div ref={endRef} />
        </div>
      )}

      <div className={x.compose}>
        <Textarea rows={2} maxLength={2000} placeholder={t('admin.inbox.placeholder')} value={text} onChange={(e) => setText(e.target.value)} />
        <Button onClick={send} disabled={!text.trim()} loading={reply.isPending}>
          <Send size={18} /> {t('admin.inbox.send')}
        </Button>
      </div>
      <p className={s.total}>{t('admin.inbox.sendHint')}</p>
    </div>
  )
}
