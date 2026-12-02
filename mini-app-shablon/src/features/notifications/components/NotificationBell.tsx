import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { Bell } from 'lucide-react'
import { paths } from '@/shared/config'
import { cn } from '@/shared/utils'
import { useUnreadCount } from '../api/notifications'
import s from './NotificationBell.module.css'

/** Sarlavhadagi qo'ng'iroqcha: o'qilmaganlar soni bilan, bosilsa ro'yxat ochiladi. */
export function NotificationBell({ className }: { className?: string }) {
  const { t } = useTranslation()
  const unread = useUnreadCount()
  const n = unread.data ?? 0
  return (
    <Link to={paths.notifications} className={cn(s.bell, className)} aria-label={t('notif.title')}>
      <Bell size={22} strokeWidth={1.9} />
      {n > 0 && <span className={s.badge}>{n > 99 ? '99+' : n}</span>}
    </Link>
  )
}
