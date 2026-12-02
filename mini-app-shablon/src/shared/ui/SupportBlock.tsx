import { useTranslation } from 'react-i18next'
import { Headset, Phone, Send } from 'lucide-react'
import { SUPPORT_CONTACT } from '@/shared/config'
import { openTelegramLink } from '@/shared/lib/telegram'
import { Button } from './Button'
import { Section } from './Card'
import s from './ui.module.css'

/** Yo'riqnoma oxiri: admin bilan aloqa — katta raqam, qo'ng'iroq va Telegram tugmalari. */
export function SupportBlock() {
  const { t } = useTranslation()
  const { username, phone, phoneLabel } = SUPPORT_CONTACT
  return (
    <Section icon={Headset} title={t('home.supportTitle')} className={s.supportBlock}>
      <p className={s.supportText}>{t('home.supportText')}</p>
      <a href={`tel:${phone}`} className={s.supportPhone}>
        {phoneLabel}
      </a>
      <div className={s.supportButtons}>
        <Button block onClick={() => openTelegramLink(`https://t.me/${username}`)}>
          <Send size={18} /> @{username}
        </Button>
        <Button block variant="secondary" onClick={() => (window.location.href = `tel:${phone}`)}>
          <Phone size={18} /> {t('home.supportCall')}
        </Button>
      </div>
    </Section>
  )
}
