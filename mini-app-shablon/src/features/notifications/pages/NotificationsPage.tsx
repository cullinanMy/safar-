import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { BadgeCheck, Bell, BellRing, CarTaxiFront, CheckCheck, Megaphone, Phone, ShieldAlert, Star, UserPlus, type LucideIcon } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { latinToCyrillic } from '@/shared/i18n/translit'
import { Button, ErrorState, Page, PageLoader, Spinner } from '@/shared/ui'
import { cn, formatDate } from '@/shared/utils'
import { type AppNotification, type NotificationKind, useMarkAllRead, useMarkRead, useNotifications } from '../api/notifications'
import s from './NotificationsPage.module.css'

const ICONS: Record<NotificationKind, LucideIcon> = {
  match: CarTaxiFront,
  subscription: BellRing,
  contact: Phone,
  followup: CheckCheck,
  rating: Star,
  verification: BadgeCheck,
  broadcast: Megaphone,
  blocked: ShieldAlert,
  referral: UserPlus,
}

export default function NotificationsPage() {
  const { t, i18n } = useTranslation()
  const navigate = useNavigate()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const list = useNotifications()
  const markRead = useMarkRead()
  const markAll = useMarkAllRead()
  const items = list.data?.pages.flatMap((p) => p.items) ?? []
  const unread = list.data?.pages[0]?.unread ?? 0
  // Server matnlari o'zbekcha lotinda keladi — kirill tanlanganda shu yerda o'giriladi
  const tx = (text: string) => (i18n.language === 'uz-Cyrl' ? latinToCyrillic(text) : text)

  const open = (n: AppNotification) => {
    haptic.impact('light')
    if (!n.read) markRead.mutate(n.id)
    if (n.url) navigate(n.url)
  }

  return (
    <Page title={t('notif.title')}>
      {list.isPending ? (
        <PageLoader />
      ) : list.isError ? (
        <ErrorState message={errorText(list.error)} onRetry={list.refetch} />
      ) : items.length === 0 ? (
        <div className={s.empty}>
          <Bell size={44} strokeWidth={1.5} className={s.emptyIcon} />
          <p className={s.emptyTitle}>{t('notif.empty')}</p>
          <p className={s.emptyHint}>{t('notif.emptyHint')}</p>
        </div>
      ) : (
        <>
          {unread > 0 && (
            <div className={s.toolbar}>
              <span className={s.unread}>{t('notif.unread', { n: unread })}</span>
              <button type="button" className={s.readAll} disabled={markAll.isPending} onClick={() => markAll.mutate()}>
                <CheckCheck size={16} /> {t('notif.readAll')}
              </button>
            </div>
          )}
          <ul className={s.list}>
            {items.map((n) => {
              const Icon = ICONS[n.kind] ?? Bell
              return (
                <li key={n.id}>
                  <button type="button" className={cn(s.item, !n.read && s.itemUnread)} onClick={() => open(n)}>
                    <span className={cn(s.icon, !n.read && s.iconUnread)}>
                      <Icon size={20} strokeWidth={1.8} />
                    </span>
                    <span className={s.text}>
                      <span className={s.title}>{tx(n.title)}</span>
                      {n.body && <span className={s.body}>{tx(n.body)}</span>}
                      <span className={s.time}>
                        {formatDate(n.created_at, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' }, i18n.language as 'uz')}
                      </span>
                    </span>
                    {!n.read && <span className={s.dot} />}
                  </button>
                </li>
              )
            })}
          </ul>
          {list.hasNextPage && (
            <Button variant="secondary" block loading={list.isFetchingNextPage} onClick={() => list.fetchNextPage()}>
              {t('admin.more')}
            </Button>
          )}
          {list.isFetching && !list.isFetchingNextPage && <Spinner size={16} />}
        </>
      )}
    </Page>
  )
}
