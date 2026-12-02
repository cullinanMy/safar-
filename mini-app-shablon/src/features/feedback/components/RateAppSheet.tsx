import { type ReactNode, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { Button, Sheet, Stars, Textarea } from '@/shared/ui'
import { useSendFeedback } from '../api/feedback'
import s from './RateAppSheet.module.css'

interface Props {
  open: boolean
  onClose: () => void
  /** "Topdim" bilan yopilgan e'lon (ixtiyoriy) */
  listingId?: string
  /** Sarlavha ostidagi matn */
  intro?: ReactNode
}

/** Ilovani baholash: 1–5 yulduz + taklif/izoh. */
export function RateAppSheet({ open, onClose, listingId, intro }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const send = useSendFeedback()
  const [rating, setRating] = useState(0)
  const [comment, setComment] = useState('')

  const close = () => {
    onClose()
    // keyingi ochilishda toza forma
    setRating(0)
    setComment('')
    send.reset()
  }

  const submit = () => {
    if (!rating) return
    send.mutate(
      { rating, comment: comment.trim() || undefined, listing_id: listingId },
      { onSuccess: () => haptic.success(), onError: () => haptic.error() },
    )
  }

  return (
    <Sheet
      open={open}
      onClose={close}
      title={send.isSuccess ? undefined : t('feedback.title')}
      footer={
        send.isSuccess ? (
          <Button block onClick={close}>
            {t('feedback.done')}
          </Button>
        ) : (
          <>
            <Button variant="secondary" onClick={close}>
              {t('feedback.skip')}
            </Button>
            <Button disabled={!rating} loading={send.isPending} onClick={submit}>
              {t('feedback.send')}
            </Button>
          </>
        )
      }
    >
      {send.isSuccess ? (
        <div className={s.thanks}>
          <span className={s.thanksEmoji}>🙏</span>
          <span className={s.thanksTitle}>{t('feedback.thanks')}</span>
          <span className={s.intro}>{t('feedback.thanksHint')}</span>
        </div>
      ) : (
        <>
          {intro && <p className={s.intro}>{intro}</p>}
          <Stars value={rating} onChange={setRating} />
          <Textarea
            rows={3}
            maxLength={1000}
            placeholder={t('feedback.placeholder')}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
          />
          {send.isError && <p className={s.error}>{errorText(send.error)}</p>}
        </>
      )}
    </Sheet>
  )
}
