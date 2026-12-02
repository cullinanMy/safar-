import { useTranslation } from 'react-i18next'
import { Copy, Check, Share2, UserPlus } from 'lucide-react'
import { useClipboard, useHaptic } from '@/shared/hooks'
import { openTelegramLink } from '@/shared/lib/telegram'
import { Button, Section } from '@/shared/ui'
import { formatNumber } from '@/shared/utils'
import { useReferral } from '../api/referral'
import s from './InviteCard.module.css'

/** Profil: "Do'stlarni taklif qilish" — shaxsiy havola, ulashish, nechta odam qo'shilgani. */
export function InviteCard() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const { copy, copied } = useClipboard()
  const ref = useReferral()
  if (ref.isPending || ref.isError || !ref.data.link) return null
  const { link, invited } = ref.data

  const share = () => {
    haptic.impact('light')
    openTelegramLink(`https://t.me/share/url?url=${encodeURIComponent(link)}&text=${encodeURIComponent(t('invite.shareText'))}`)
  }

  return (
    <Section icon={UserPlus} title={t('invite.title')}>
      <p className={s.lead}>{t('invite.lead')}</p>
      <div className={s.counter}>
        <span className={s.count}>{formatNumber(invited)}</span>
        <span className={s.countLabel}>{t('invite.count')}</span>
      </div>
      <button
        type="button"
        className={s.link}
        onClick={() => {
          haptic.selection()
          void copy(link)
        }}
      >
        <span className={s.linkText}>{link.replace('https://', '')}</span>
        {copied ? <Check size={18} /> : <Copy size={18} />}
      </button>
      <Button block onClick={share}>
        <Share2 size={18} /> {t('invite.share')}
      </Button>
    </Section>
  )
}
