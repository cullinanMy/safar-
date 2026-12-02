import { useTranslation } from 'react-i18next'
import { Check, Copy, HeartHandshake } from 'lucide-react'
import { useClipboard, useHaptic } from '@/shared/hooks'
import { formatCardNumber, useSupportCard, type SupportCard as SupportCardData } from '../api/support'
import s from './SupportCard.module.css'

/** Faqat ko'rinish: admin panelda oldindan ko'rish uchun ham ishlatiladi. */
export function SupportCardView({ card }: { card: SupportCardData }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const { copy, copied } = useClipboard()

  return (
    <div className={s.card}>
      <div className={s.head}>
        <HeartHandshake size={22} strokeWidth={1.9} />
        {t('support.title')}
      </div>
      <p className={s.text}>{card.note || t('support.text')}</p>
      <button
        type="button"
        className={s.numberRow}
        onClick={async () => {
          if (await copy(card.card_number)) haptic.success()
        }}
        aria-label={t('support.copy')}
      >
        <span className={s.number}>{formatCardNumber(card.card_number)}</span>
        <span className={s.copy}>
          {copied ? <Check size={18} /> : <Copy size={18} />}
          {copied ? t('common.copied') : t('support.copy')}
        </span>
      </button>
      {(card.network || card.holder || card.bank) && (
        <div className={s.meta}>
          {card.network && <span className={s.network}>{card.network}</span>}
          {card.holder && <span>{card.holder}</span>}
          {card.bank && <span>{card.bank}</span>}
        </div>
      )}
    </div>
  )
}

/** "Loyihani qo'llab-quvvatlash" kartasi. Admin o'chirib qo'ysa yoki yuklanmasa — hech narsa chiqmaydi. */
export function SupportCard() {
  const card = useSupportCard()
  if (!card.data?.enabled || !card.data.card_number) return null
  return <SupportCardView card={card.data} />
}
