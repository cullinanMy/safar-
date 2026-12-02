import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { RateAppSheet } from '@/features/feedback'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Sheet, Spinner } from '@/shared/ui'
import { useCloseListingMutation } from '../api/listings.queries'
import { RateUserSheet } from './RateUserSheet'
import type { CloseReason, Listing } from '../model/types'
import s from './FoundSheet.module.css'

interface Props {
  listing: Listing
  open: boolean
  onClose: () => void
}

/**
 * "Topdim": e'lonni bir bosishda o'chiradi (endi qo'ng'iroq qilishmaydi),
 * keyin ilovani baholashni so'raydi.
 */
export function FoundSheet({ listing, open, onClose }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const close = useCloseListingMutation()
  const [rate, setRate] = useState<CloseReason | null>(null)
  // Safar orqali topilgan bo'lsa avval "kim bilan ketdingiz?" so'raladi
  const [rateUser, setRateUser] = useState(false)
  const isOffer = listing.kind === 'offer'

  const options: { reason: CloseReason; emoji: string; title: string; hint: string }[] = [
    {
      reason: 'found_safar',
      emoji: '🎉',
      title: isOffer ? t('found.safarOffer') : t('found.safarRequest'),
      hint: t('found.safarHint'),
    },
    { reason: 'found_other', emoji: '👍', title: t('found.other'), hint: t('found.otherHint') },
    { reason: 'cancelled', emoji: '🗓', title: t('found.cancelled'), hint: t('found.cancelledHint') },
  ]

  const pick = (reason: CloseReason) => {
    if (close.isPending) return
    haptic.impact('medium')
    close.mutate(
      { id: listing.id, reason },
      {
        onSuccess: () => {
          haptic.success()
          onClose()
          if (reason === 'found_safar') setRateUser(true)
          else setRate(reason)
        },
        onError: (error) => {
          haptic.error()
          void showAlert(errorText(error))
        },
      },
    )
  }

  return (
    <>
      <Sheet open={open} onClose={onClose} title={t('found.title')}>
        <p className={s.lead}>{t('found.lead')}</p>
        <div className={s.options}>
          {options.map((o) => (
            <button key={o.reason} type="button" className={s.option} disabled={close.isPending} onClick={() => pick(o.reason)}>
              <span className={s.emoji}>{close.isPending && close.variables?.reason === o.reason ? <Spinner size={24} /> : o.emoji}</span>
              <span className={s.text}>
                <span className={s.title}>{o.title}</span>
                <span className={s.hint}>{o.hint}</span>
              </span>
            </button>
          ))}
        </div>
      </Sheet>
      <RateUserSheet
        listing={listing}
        open={rateUser}
        onClose={() => {
          setRateUser(false)
          setRate('found_safar')
        }}
      />
      <RateAppSheet
        open={rate !== null}
        onClose={() => setRate(null)}
        listingId={listing.id}
        intro={rate === 'found_safar' ? t('found.rateIntroSafar') : t('found.rateIntro')}
      />
    </>
  )
}
