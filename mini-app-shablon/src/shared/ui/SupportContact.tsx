import { useTranslation } from 'react-i18next'
import { SUPPORT_CONTACT } from '@/shared/config'
import { openTelegramLink } from '@/shared/lib/telegram'
import s from './ui.module.css'

/** "Tezkor aloqa: @capgopp · +998 …" — Telegram akkaunt va telefon havola sifatida. */
export function SupportContact() {
  const { t } = useTranslation()
  const { username, phone, phoneLabel } = SUPPORT_CONTACT
  return (
    <span className={s.supportLine}>
      {t('home.support')}{' '}
      <a
        href={`https://t.me/${username}`}
        className={s.supportLink}
        onClick={(e) => {
          e.preventDefault()
          openTelegramLink(`https://t.me/${username}`)
        }}
      >
        @{username}
      </a>
      {' · '}
      <a href={`tel:${phone}`} className={s.supportLink}>
        {phoneLabel}
      </a>
    </span>
  )
}
