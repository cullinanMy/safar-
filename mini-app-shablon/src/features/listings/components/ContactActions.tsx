import { useTranslation } from 'react-i18next'
import { Copy, Phone, Send } from 'lucide-react'
import { useClipboard, useHaptic } from '@/shared/hooks'
import { openTelegramProfile } from '@/shared/lib/telegram'
import { Button } from '@/shared/ui'
import { formatPhone, phoneHref } from '@/shared/utils'
import { useRecordContact } from '../api/listings.queries'
import type { Listing } from '../model/types'
import s from './ContactActions.module.css'

/** Qo'ng'iroq — asosiy yo'l. tel: ochilmasa, nusxalash va Telegram zaxira. */
export function ContactActions({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const { copy, copied } = useClipboard()
  const record = useRecordContact()
  // Bog'lanish qayd etiladi — keyin "kim bilan ketdingiz?" ro'yxati shundan tuziladi
  const touch = () => record.mutate(listing.id)

  return (
    <div className={s.actions}>
      <a
        className={s.call}
        href={phoneHref(listing.phone)}
        onClick={() => {
          haptic.impact('medium')
          touch()
        }}
      >
        <Phone size={22} />
        <span>
          <span className={s.callLabel}>{t('listings.call')}</span>
          <span className={s.phone}>{formatPhone(listing.phone)}</span>
        </span>
      </a>
      <div className={s.secondary}>
        <Button
          variant="secondary"
          onClick={async () => {
            touch()
            if (await copy(listing.phone)) haptic.success()
          }}
        >
          <Copy size={18} /> {copied ? t('common.copied') : t('listings.copyPhone')}
        </Button>
        {listing.owner.username && (
          <Button
            variant="secondary"
            onClick={() => {
              touch()
              openTelegramProfile(listing.owner.username)
            }}
          >
            <Send size={18} /> {t('listings.writeTelegram')}
          </Button>
        )}
      </div>
    </div>
  )
}
