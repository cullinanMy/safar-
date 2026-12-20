import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Eye, Search } from 'lucide-react'
import { ListingCard } from '@/features/listings'
import { useDebounce, useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert, showConfirm } from '@/shared/lib/telegram'
import { Button, Chip, ChipRow, EmptyState, ErrorState, Input, Spinner } from '@/shared/ui'
import { cn } from '@/shared/utils'
import { useAdminListings, useCloseListing } from '../api/admin'
import type { CloseReason } from '@/features/listings'
import type { AdminListing, ListingFilter } from '../model/types'
import { ListingAudienceSheet } from './ListingAudienceSheet'
import s from './admin.module.css'

export function AdminListingRow({ listing }: { listing: AdminListing }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const close = useCloseListing()
  const [audience, setAudience] = useState(false)

  const onClose = async () => {
    if (!(await showConfirm(t('admin.listings.confirmClose')))) return
    close.mutate(listing.id, {
      onSuccess: () => haptic.success(),
      onError: (e) => void showAlert(errorText(e)),
    })
  }

  return (
    <div className={s.listingBox}>
      <ListingCard listing={listing} />
      <div className={s.listingBar}>
        <span>
          {listing.owner.first_name || '—'} · ID {listing.owner_telegram_id}
        </span>
        {listing.owner_blocked && <span className={cn(s.badge, s.badgeDanger)}>{t('admin.listings.ownerBlocked')}</span>}
        {listing.status === 'active' ? (
          <Button variant="danger" loading={close.isPending} onClick={onClose}>
            {t('admin.listings.close')}
          </Button>
        ) : (
          // Yopilgan: nima bilan tugagani (Safar orqali topdi / boşqa joydan / bölmadi / javobsiz / admin)
          <span className={cn(s.badge, listing.close_reason === 'found_safar' && s.badgeAccent)}>
            {listing.close_reason ? t(`admin.listings.reason_${listing.close_reason}`) : t('admin.listings.closed')}
          </span>
        )}
      </div>
      <button type="button" className={s.audienceBtn} onClick={() => setAudience(true)}>
        <Eye size={16} /> {t('admin.audience.open')}
      </button>
      <ListingAudienceSheet listingId={audience ? listing.id : null} onClose={() => setAudience(false)} />
    </div>
  )
}

export function ListingsTab() {
  const { t } = useTranslation()
  const errorText = useErrorMessage()
  const [kind, setKind] = useState<ListingFilter['kind']>('')
  const [status, setStatus] = useState<'' | 'active' | 'closed'>('active')
  const [reason, setReason] = useState<CloseReason | ''>('')
  const [search, setSearch] = useState('')
  const debounced = useDebounce(search.trim().replace(/^@/, ''), 400)
  const listings = useAdminListings({ kind, status: status === 'closed' && reason ? `closed:${reason}` : status, search: debounced })
  const items = listings.data?.pages.flatMap((p) => p.items) ?? []
  const total = listings.data?.pages[0]?.total ?? 0

  const kinds: { value: ListingFilter['kind']; label: string }[] = [
    { value: '', label: t('admin.all') },
    { value: 'offer', label: t('admin.listings.offers') },
    { value: 'request', label: t('admin.listings.requests') },
  ]
  const reasons: CloseReason[] = ['found_safar', 'found_other', 'cancelled', 'expired', 'admin']
  const statuses: { value: '' | 'active' | 'closed'; label: string }[] = [
    { value: 'active', label: t('admin.listings.active') },
    { value: 'closed', label: t('admin.listings.closed') },
  ]

  return (
    <div className={s.stack}>
      <div style={{ position: 'relative' }}>
        <Input type="search" value={search} onChange={(e) => setSearch(e.target.value)} placeholder={t('admin.listings.search')} style={{ paddingLeft: 42 }} />
        <Search size={18} style={{ position: 'absolute', left: 14, top: '50%', transform: 'translateY(-50%)', opacity: 0.5 }} />
      </div>
      <ChipRow>
        {kinds.map((k) => (
          <Chip key={`k${k.value}`} active={kind === k.value} onClick={() => setKind(k.value)}>
            {k.label}
          </Chip>
        ))}
        {statuses.map((st) => (
          // Faol/Yopilgan: qayta bosilsa filtr olib tashlanadi
          <Chip
            key={`s${st.value}`}
            active={status === st.value}
            onClick={() => {
              setStatus(status === st.value ? '' : st.value)
              setReason('')
            }}
          >
            {st.label}
          </Chip>
        ))}
      </ChipRow>
      {status === 'closed' && (
        <>
          <span className={s.total}>{t('admin.listings.reasonsTitle')}</span>
          <ChipRow wrap>
            <Chip active={reason === ''} onClick={() => setReason('')}>
              {t('admin.all')}
            </Chip>
            {reasons.map((r) => (
              <Chip key={r} active={reason === r} onClick={() => setReason(reason === r ? '' : r)}>
                {t(`admin.listings.reason_${r}`)}
              </Chip>
            ))}
          </ChipRow>
          {reason === 'expired' && <p className={s.reasonHint}>{t('admin.listings.reasonsHint')}</p>}
        </>
      )}
      {listings.isPending ? (
        <Spinner size={24} />
      ) : listings.isError ? (
        <ErrorState message={errorText(listings.error)} onRetry={listings.refetch} />
      ) : items.length === 0 ? (
        <EmptyState />
      ) : (
        <>
          <span className={s.total}>{t('admin.found', { n: total })}</span>
          {items.map((l) => (
            <AdminListingRow key={l.id} listing={l} />
          ))}
          {listings.hasNextPage && (
            <Button variant="secondary" loading={listings.isFetchingNextPage} onClick={() => listings.fetchNextPage()}>
              {t('admin.more')}
            </Button>
          )}
        </>
      )}
    </div>
  )
}
