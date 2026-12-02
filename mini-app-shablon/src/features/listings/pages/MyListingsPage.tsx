import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { useState } from 'react'
import { CheckCircle2, ClipboardList, RotateCcw } from 'lucide-react'
import { paths } from '@/shared/config'
import { useErrorMessage } from '@/shared/hooks'
import { Banner, Button, ErrorState, Page, PageLoader } from '@/shared/ui'
import { useMyListingsQuery } from '../api/listings.queries'
import { FoundSheet } from '../components/FoundSheet'
import { ListingCard } from '../components/ListingCard'
import { RecurringList } from '../components/RecurringList'
import { isPast } from '../model/departure'
import type { Listing } from '../model/types'
import s from './pages.module.css'

export default function MyListingsPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const errorText = useErrorMessage()
  const mine = useMyListingsQuery()
  // Sheet yopilgandan keyin ham baho oynasi ko'rinishi uchun e'lon saqlanib turadi
  const [target, setTarget] = useState<Listing | null>(null)
  const [open, setOpen] = useState(false)

  if (mine.isPending) return <PageLoader />
  if (mine.isError) return <ErrorState message={errorText(mine.error)} onRetry={mine.refetch} />

  // Faollari tepada, keyin yopilgan va eskirganlar
  const isActive = (l: (typeof mine.data)[number]) => l.status === 'active' && !isPast(l.departs_at)
  const sorted = [...mine.data.filter(isActive), ...mine.data.filter((l) => !isActive(l))]

  return (
    <Page title={t('my.title')}>
      <RecurringList />
      {sorted.length === 0 ? (
        <div className={s.empty}>
          <ClipboardList size={44} strokeWidth={1.5} className={s.emptyIcon} />
          <p className={s.emptyTitle}>{t('my.empty')}</p>
          <Button onClick={() => navigate(paths.listingNew)}>{t('listings.postOwn')}</Button>
        </div>
      ) : (
        <>
          {sorted.some(isActive) && <Banner title={t('found.bannerTitle')}>{t('found.nudge')}</Banner>}
          <div className={s.list}>
            {sorted.map((listing) => (
              <div key={listing.id} className={s.list}>
                <ListingCard listing={listing} showStatus />
                {!isActive(listing) && (
                  <div className={s.foundRow}>
                    <Button variant="secondary" onClick={() => navigate(paths.listingNew, { state: { repeat: listing } })}>
                      <RotateCcw size={18} /> {t('repeat.button')}
                    </Button>
                  </div>
                )}
                {isActive(listing) && (
                  <div className={s.foundRow}>
                    <Button
                      onClick={() => {
                        setTarget(listing)
                        setOpen(true)
                      }}
                    >
                      <CheckCircle2 size={18} /> {t('found.button')}
                    </Button>
                  </div>
                )}
              </div>
            ))}
          </div>
        </>
      )}
      {target && <FoundSheet listing={target} open={open} onClose={() => setOpen(false)} />}
    </Page>
  )
}
