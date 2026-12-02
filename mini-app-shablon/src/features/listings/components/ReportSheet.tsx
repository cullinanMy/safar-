import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { Button, Sheet, Textarea } from '@/shared/ui'
import { useReport } from '../api/listings.queries'
import type { Listing, ReportReason } from '../model/types'
import s from './FoundSheet.module.css'

const REASONS: { reason: ReportReason; emoji: string }[] = [
  { reason: 'fake', emoji: '🚫' },
  { reason: 'wrong_phone', emoji: '📵' },
  { reason: 'rude', emoji: '😠' },
  { reason: 'no_show', emoji: '⏰' },
  { reason: 'other', emoji: '✏️' },
]

/** "Şikoyat qiliş": sabab + ixtiyoriy izoh → admin ko'radi. */
export function ReportSheet({ listing, open, onClose }: { listing: Listing; open: boolean; onClose: () => void }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const report = useReport()
  const [reason, setReason] = useState<ReportReason | null>(null)
  const [comment, setComment] = useState('')

  const close = () => {
    onClose()
    setReason(null)
    setComment('')
    report.reset()
  }

  const submit = () => {
    if (!reason) return
    report.mutate(
      { listing_id: listing.id, reason, comment: comment.trim() || undefined },
      { onSuccess: () => haptic.success(), onError: () => haptic.error() },
    )
  }

  return (
    <Sheet
      open={open}
      onClose={close}
      title={report.isSuccess ? undefined : t('report.title')}
      footer={
        report.isSuccess ? (
          <Button block onClick={close}>
            {t('feedback.done')}
          </Button>
        ) : (
          <>
            <Button variant="secondary" onClick={close}>
              {t('common.cancel')}
            </Button>
            <Button disabled={!reason || (reason === 'other' && !comment.trim())} loading={report.isPending} onClick={submit}>
              {t('report.send')}
            </Button>
          </>
        )
      }
    >
      {report.isSuccess ? (
        <p className={s.lead}>✅ {t('report.thanks')}</p>
      ) : (
        <>
          <p className={s.lead}>{t('report.lead')}</p>
          <div className={s.options} style={{ marginTop: 12 }}>
            {REASONS.map((r) => (
              <button
                key={r.reason}
                type="button"
                className={s.option}
                style={reason === r.reason ? { outline: '2px solid var(--color-accent)' } : undefined}
                onClick={() => {
                  haptic.selection()
                  setReason(r.reason)
                }}
              >
                <span className={s.emoji}>{r.emoji}</span>
                <span className={s.text}>
                  <span className={s.title}>{t(`report.reason_${r.reason}`)}</span>
                </span>
              </button>
            ))}
          </div>
          {reason && (
            <div style={{ marginTop: 12 }}>
              <Textarea
                value={comment}
                onChange={(e) => setComment(e.target.value)}
                placeholder={t('report.placeholder')}
                rows={2}
                maxLength={500}
              />
            </div>
          )}
          {report.isError && <p className={s.lead}>{errorText(report.error)}</p>}
        </>
      )}
    </Sheet>
  )
}
