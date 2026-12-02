import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Star } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { Button, Chip, ChipRow, EmptyState, ErrorState, Section, Spinner } from '@/shared/ui'
import { formatDate } from '@/shared/utils'
import { useAdminFeedback, useAdminStats } from '../api/admin'
import s from './admin.module.css'

/** Ilovaga baholar va takliflar. */
export function FeedbackTab() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const [rating, setRating] = useState(0)
  const stats = useAdminStats()
  const list = useAdminFeedback(rating)
  const items = list.data?.pages.flatMap((p) => p.items) ?? []

  return (
    <div className={s.stack}>
      {stats.data && (
        <Section icon={Star} title={t('admin.feedback.average')}>
          <div className={s.big}>
            <span className={s.bigValue}>{stats.data.rating_avg ? stats.data.rating_avg.toFixed(1) : '—'}</span>
            <span className={s.total}>{t('admin.feedback.count', { n: stats.data.feedback_total })}</span>
          </div>
        </Section>
      )}
      <ChipRow>
        {[0, 5, 4, 3, 2, 1].map((n) => (
          <Chip
            key={n}
            active={rating === n}
            onClick={() => {
              haptic.selection()
              setRating(n)
            }}
          >
            {n === 0 ? t('admin.all') : `${n} ★`}
          </Chip>
        ))}
      </ChipRow>
      {list.isPending ? (
        <Spinner size={24} />
      ) : list.isError ? (
        <ErrorState message={errorText(list.error)} onRetry={list.refetch} />
      ) : items.length === 0 ? (
        <EmptyState />
      ) : (
        <>
          {items.map((f) => (
            <div key={f.id} className={s.row}>
              <div className={s.rowHead}>
                <span className={s.stars}>{'★'.repeat(f.rating) + '☆'.repeat(5 - f.rating)}</span>
                <span className={s.name} />
                {f.listing_id && <span className={s.badge}>{t('admin.feedback.afterFound')}</span>}
              </div>
              {f.comment ? <p className={s.comment}>{f.comment}</p> : <span className={s.total}>{t('admin.feedback.noComment')}</span>}
              <div className={s.meta}>
                <span>{f.author_name || `ID ${f.author_telegram_id}`}</span>
                {f.author_username && <span>@{f.author_username}</span>}
                <span>{formatDate(f.created_at, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })}</span>
              </div>
            </div>
          ))}
          {list.hasNextPage && (
            <Button variant="secondary" loading={list.isFetchingNextPage} onClick={() => list.fetchNextPage()}>
              {t('admin.more')}
            </Button>
          )}
        </>
      )}
    </div>
  )
}
