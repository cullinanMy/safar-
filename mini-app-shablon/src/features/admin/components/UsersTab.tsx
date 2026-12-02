import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { ChevronRight, Search, ShieldAlert } from 'lucide-react'
import { useDebounce, useErrorMessage, useHaptic } from '@/shared/hooks'
import { Button, Chip, ChipRow, EmptyState, ErrorState, Input, Spinner } from '@/shared/ui'
import { carName, toAdminUser } from '@/shared/config'
import { cn, formatDate, formatPhone, phoneHref } from '@/shared/utils'
import { useAdminUsers } from '../api/admin'
import type { AdminUser, UserFilter } from '../model/types'
import { BlockControls } from './BlockControls'
import s from './admin.module.css'

function UserRow({ user }: { user: AdminUser }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const name = [user.first_name, user.last_name].filter(Boolean).join(' ') || `ID ${user.telegram_id}`
  const car = [carName(user.car_brand), user.car_model].filter(Boolean).join(' · ')

  return (
    <div className={s.row}>
      {/* sarlavha bosilsa — foydalanuvchi sahifasi (statistika, baholar, e'lonlar, shikoyatlar) */}
      <Link to={toAdminUser(user.id)} className={s.rowLink} onClick={() => haptic.selection()}>
        <div className={s.rowHead}>
          {user.avatar_url && <img src={user.avatar_url} alt="" className={s.userAvatar} loading="lazy" />}
          <span className={s.name}>{name}</span>
          {user.is_admin && <span className={cn(s.badge, s.badgeAccent)}>{t('admin.users.admin')}</span>}
          {user.blocked && <span className={cn(s.badge, s.badgeDanger)}>{t('admin.users.blocked')}</span>}
          <span className={s.badge}>
            {user.role === 'driver' ? t('admin.users.driver') : user.role === 'passenger' ? t('admin.users.passenger') : t('admin.users.noRole')}
          </span>
          <ChevronRight size={18} className={s.rowChevron} />
        </div>
      </Link>
      <div className={s.meta}>
        {user.username && <span>@{user.username}</span>}
        {user.phone && <a href={phoneHref(user.phone)}>{formatPhone(user.phone)}</a>}
        <span>ID {user.telegram_id}</span>
        {car && <span>{car}</span>}
        <span>{t('admin.users.listings', { n: user.listings_count })}</span>
        <span>{formatDate(user.created_at, { day: '2-digit', month: '2-digit', year: 'numeric' })}</span>
      </div>
      {user.blocked && user.blocked_reason && (
        <div className={s.reason}>
          <ShieldAlert size={16} /> {user.blocked_reason}
        </div>
      )}
      <BlockControls user={user} />
    </div>
  )
}

export function UsersTab() {
  const { t } = useTranslation()
  const errorText = useErrorMessage()
  const [role, setRole] = useState<UserFilter['role'] | 'blocked'>('')
  const [search, setSearch] = useState('')
  const debounced = useDebounce(search.trim().replace(/^@/, ''), 400)
  const users = useAdminUsers({ role: role === 'blocked' ? '' : role, search: debounced, blocked: role === 'blocked' })
  const items = users.data?.pages.flatMap((p) => p.items) ?? []
  const total = users.data?.pages[0]?.total ?? 0

  const roles: { value: UserFilter['role'] | 'blocked'; label: string }[] = [
    { value: '', label: t('admin.all') },
    { value: 'driver', label: t('admin.users.drivers') },
    { value: 'passenger', label: t('admin.users.passengers') },
    { value: 'blocked', label: `🚫 ${t('admin.users.blockedOnly')}` },
  ]

  return (
    <div className={s.stack}>
      <div style={{ position: 'relative' }}>
        <Input type="search" value={search} onChange={(e) => setSearch(e.target.value)} placeholder={t('admin.users.search')} style={{ paddingLeft: 42 }} />
        <Search size={18} style={{ position: 'absolute', left: 14, top: '50%', transform: 'translateY(-50%)', opacity: 0.5 }} />
      </div>
      <ChipRow>
        {roles.map((r) => (
          <Chip key={r.value} active={role === r.value} onClick={() => setRole(r.value)}>
            {r.label}
          </Chip>
        ))}
      </ChipRow>
      {users.isPending ? (
        <Spinner size={24} />
      ) : users.isError ? (
        <ErrorState message={errorText(users.error)} onRetry={users.refetch} />
      ) : items.length === 0 ? (
        <EmptyState />
      ) : (
        <>
          <span className={s.total}>{t('admin.found', { n: total })}</span>
          {items.map((u) => (
            <UserRow key={u.id} user={u} />
          ))}
          {users.hasNextPage && (
            <Button variant="secondary" loading={users.isFetchingNextPage} onClick={() => users.fetchNextPage()}>
              {t('admin.more')}
            </Button>
          )}
        </>
      )}
    </div>
  )
}
