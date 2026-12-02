import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { CalendarDays, ChevronLeft, ChevronRight } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { Button, Calendar, Chip, ChipRow, EmptyState, ErrorState, Section, Spinner } from '@/shared/ui'
import { addDays, formatDay, toDateInput } from '@/shared/utils'
import { useAdminListings } from '../api/admin'
import type { ListingFilter } from '../model/types'
import { AdminListingRow } from './ListingsTab'
import s from './admin.module.css'

/** Kun bo'yicha reyslar: kalendar (o'tgan kunlar ham) → shu kuni jo'naydigan hamma e'lonlar, yopilganlari bilan. */
export function DayTab() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const [day, setDay] = useState(() => toDateInput(new Date()))
  const [kind, setKind] = useState<ListingFilter['kind']>('')
  const [showCal, setShowCal] = useState(false)
  const listings = useAdminListings({ kind, status: '', search: '', day })
  const items = listings.data?.pages.flatMap((p) => p.items) ?? []
  const total = listings.data?.pages[0]?.total ?? 0
  const offers = items.filter((l) => l.kind === 'offer').length
  const shift = (n: number) => {
    haptic.selection()
    setDay(toDateInput(addDays(new Date(`${day}T12:00`), n)))
  }

  const kinds: { value: ListingFilter['kind']; label: string }[] = [
    { value: '', label: t('admin.all') },
    { value: 'offer', label: t('admin.listings.offers') },
    { value: 'request', label: t('admin.listings.requests') },
  ]

  return (
    <div className={s.stack}>
      <div className={s.dayNav}>
        <button type="button" className={s.dayArrow} aria-label="−1" onClick={() => shift(-1)}>
          <ChevronLeft size={22} />
        </button>
        <button
          type="button"
          className={s.dayPick}
          onClick={() => {
            haptic.selection()
            setShowCal((v) => !v)
          }}
        >
          <CalendarDays size={18} />
          <span>{formatDay(`${day}T12:00`, 'long')}</span>
        </button>
        <button type="button" className={s.dayArrow} aria-label="+1" onClick={() => shift(1)}>
          <ChevronRight size={22} />
        </button>
      </div>
      {showCal && (
        <Section icon={CalendarDays} title={t('admin.day.pick')}>
          <Calendar
            value={day}
            onChange={(d) => {
              haptic.selection()
              setDay(d)
              setShowCal(false)
            }}
          />
        </Section>
      )}
      <ChipRow>
        {kinds.map((k) => (
          <Chip key={k.value} active={kind === k.value} onClick={() => setKind(k.value)}>
            {k.label}
          </Chip>
        ))}
      </ChipRow>
      {listings.isPending ? (
        <Spinner size={24} />
      ) : listings.isError ? (
        <ErrorState message={errorText(listings.error)} onRetry={listings.refetch} />
      ) : items.length === 0 ? (
        <EmptyState message={t('admin.day.empty')} />
      ) : (
        <>
          <span className={s.total}>{t('admin.day.summary', { n: total, offers, requests: total - offers })}</span>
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
