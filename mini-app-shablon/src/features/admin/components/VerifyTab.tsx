import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { BadgeCheck, Maximize2 } from 'lucide-react'
import { carName } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Button, Chip, ChipRow, EmptyState, ErrorState, Section, Sheet, Spinner, Textarea } from '@/shared/ui'
import { cn, formatDate, formatPhone, phoneHref } from '@/shared/utils'
import { useAdminStats, useAdminVerifications, useReviewVerification, useVerificationPhoto } from '../api/admin'
import type { AdminVerification } from '../model/types'
import { PhotoViewer } from './PhotoViewer'
import s from './admin.module.css'

type Status = 'pending' | 'approved' | 'rejected'

/** Haydovchi hujjatlari: rasmlarni ko'rish, tasdiqlash yoki rad etish. */
export function VerifyTab() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const [status, setStatus] = useState<Status>('pending')
  const stats = useAdminStats()
  const list = useAdminVerifications(status)
  const items = list.data?.pages.flatMap((p) => p.items) ?? []

  return (
    <div className={s.stack}>
      <Section icon={BadgeCheck} title={t('admin.verify.title')}>
        <p className={s.total}>{t('admin.verify.hint')}</p>
        {stats.data && <p className={s.total}>{t('admin.verify.pendingCount', { n: stats.data.verifications_pending })}</p>}
      </Section>
      <ChipRow>
        {(['pending', 'approved', 'rejected'] as const).map((st) => (
          <Chip
            key={st}
            active={status === st}
            onClick={() => {
              haptic.selection()
              setStatus(st)
            }}
          >
            {t(`admin.verify.${st}`)}
          </Chip>
        ))}
      </ChipRow>
      {list.isPending ? (
        <Spinner size={24} />
      ) : list.isError ? (
        <ErrorState message={errorText(list.error)} onRetry={list.refetch} />
      ) : items.length === 0 ? (
        <EmptyState message={t('admin.verify.empty')} />
      ) : (
        <>
          {items.map((v) => (
            <VerificationRow key={v.id} item={v} />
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

function VerificationRow({ item: v }: { item: AdminVerification }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const review = useReviewVerification()
  const [open, setOpen] = useState(false)
  const [rejecting, setRejecting] = useState(false)
  const [viewing, setViewing] = useState<number | null>(null)
  const [reason, setReason] = useState('')
  const name = [v.first_name, v.last_name].filter(Boolean).join(' ') || `ID ${v.telegram_id}`
  const car = [carName(v.car_brand), v.car_model].filter(Boolean).join(' · ')

  const decide = (approve: boolean) =>
    review.mutate(
      { id: v.id, approve, reason },
      {
        onSuccess: () => {
          haptic.success()
          setRejecting(false)
        },
        onError: (e) => void showAlert(errorText(e)),
      },
    )

  return (
    <div className={s.row}>
      <div className={s.rowHead}>
        <span className={s.name}>{name}</span>
        {/* tasdiqlangan bo'lsa bitta ✅ yetadi; holat belgisi faqat rad etilganda */}
        {v.verified ? (
          <span className={cn(s.badge, s.badgeAccent)}>✅ {t('verify.badgeShort')}</span>
        ) : (
          v.status === 'rejected' && <span className={s.badge}>{t('admin.verify.rejected')}</span>
        )}
        <span className={s.badge}>📷 {v.photos}</span>
      </div>
      <div className={s.meta}>
        {v.username && <span>@{v.username}</span>}
        {v.phone && <a href={phoneHref(v.phone)}>{formatPhone(v.phone)}</a>}
        {car && <span>🚗 {car}</span>}
        <span>{formatDate(v.submitted_at ?? v.created_at, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })}</span>
      </div>
      {v.reject_reason && <p className={s.comment}>❌ {v.reject_reason}</p>}
      {/* Qaror chiqqach rasmlar o'chiriladi — faqat kutayotganlarda ko'rsatamiz. Tugmalar ikki qatorda: rasmlar / qaror */}
      {v.status === 'pending' && (
        <Button variant="secondary" block onClick={() => setOpen((o) => !o)}>
          {open ? t('admin.verify.hidePhotos') : t('admin.verify.showPhotos')}
        </Button>
      )}
      <div className={cn(s.actions, s.actionsWrap)}>
        {v.status === 'pending' && (
          <>
            <Button loading={review.isPending && review.variables?.approve} onClick={() => decide(true)}>
              {t('admin.verify.approve')}
            </Button>
            <Button variant="danger" onClick={() => setRejecting(true)}>
              {t('admin.verify.reject')}
            </Button>
          </>
        )}
      </div>
      {v.status !== 'pending' && <p className={s.total}>{t('admin.verify.purged')}</p>}
      {open && v.status === 'pending' && (
        <div className={s.photos}>
          {Array.from({ length: v.photos }, (_, n) => (
            <Photo key={n} id={v.id} n={n} onOpen={() => setViewing(n)} />
          ))}
        </div>
      )}
      {viewing !== null && v.status === 'pending' && (
        <PhotoViewer id={v.id} count={v.photos} index={viewing} onIndex={setViewing} onClose={() => setViewing(null)} />
      )}
      <Sheet
        open={rejecting}
        onClose={() => setRejecting(false)}
        title={t('admin.verify.rejectTitle', { name })}
        footer={
          <>
            <Button variant="secondary" onClick={() => setRejecting(false)}>
              {t('common.cancel')}
            </Button>
            <Button variant="danger" loading={review.isPending} onClick={() => decide(false)}>
              {t('admin.verify.reject')}
            </Button>
          </>
        }
      >
        <p className={s.total}>{t('admin.verify.rejectHint')}</p>
        <ChipRow wrap>
          {(['blurry', 'mismatch', 'incomplete'] as const).map((r) => {
            const text = t(`admin.verify.reasons.${r}`)
            return (
              <Chip key={r} active={reason === text} onClick={() => setReason(text)}>
                {text}
              </Chip>
            )
          })}
        </ChipRow>
        <Textarea rows={3} maxLength={300} placeholder={t('admin.verify.reasonPlaceholder')} value={reason} onChange={(e) => setReason(e.target.value)} />
      </Sheet>
    </div>
  )
}

function Photo({ id, n, onOpen }: { id: string; n: number; onOpen: () => void }) {
  const { t } = useTranslation()
  const photo = useVerificationPhoto(id, n, true)
  if (photo.isPending)
    return (
      <div className={s.photoBox}>
        <Spinner size={20} />
      </div>
    )
  if (photo.isError) return <div className={s.photoBox}>{t('common.error')}</div>
  return (
    // bosilsa to'liq ekranda (Telegram ichida blob: havola yangi oynada ochilmaydi)
    <button type="button" className={s.photoBox} onClick={onOpen} aria-label={t('admin.verify.openPhoto', { n: n + 1 })}>
      <img src={photo.data} alt={`${n + 1}`} className={s.photo} />
      <span className={s.photoZoom}>
        <Maximize2 size={14} />
      </span>
    </button>
  )
}
