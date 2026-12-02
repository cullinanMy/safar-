import { useTranslation } from 'react-i18next'
import { Bell, BellRing } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { cn } from '@/shared/utils'
import { findSubscription, useSubscribe, useSubscriptions, useUnsubscribe, type SubscriptionKind } from '../api/subscriptions'
import s from './subscriptions.module.css'

interface Props {
  kind: SubscriptionKind
  from: string
  to: string
}

/**
 * "🔔 Xabar berish" — shu yo'nalishda yangi e'lon chiqsa bot yozadi.
 * Qidiruv sahifasida yo'nalish tanlangach ko'rinadi.
 */
export function RouteBell({ kind, from, to }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const subs = useSubscriptions()
  const subscribe = useSubscribe()
  const unsubscribe = useUnsubscribe()
  const current = findSubscription(subs.data, kind, from, to)
  const busy = subscribe.isPending || unsubscribe.isPending
  const full = !current && subs.data !== undefined && subs.data.items.length >= subs.data.max

  const toggle = () => {
    if (busy) return
    haptic.impact('light')
    if (current) {
      unsubscribe.mutate(current.id, { onError: (e) => void showAlert(errorText(e)) })
    } else {
      subscribe.mutate({ kind, from_region: from, to_region: to }, { onSuccess: () => haptic.success(), onError: (e) => void showAlert(errorText(e)) })
    }
  }

  return (
    <button type="button" className={cn(s.bell, current && s.bellOn)} onClick={toggle} disabled={busy || full} aria-pressed={Boolean(current)}>
      {current ? <BellRing size={18} /> : <Bell size={18} />}
      <span className={s.bellText}>
        <span>{current ? t('subs.on') : t('subs.off')}</span>
        <span className={s.bellHint}>
          {current
            ? t(kind === 'request' ? 'subs.onHintRequest' : 'subs.onHintOffer')
            : full
              ? t('subs.full', { n: subs.data?.max ?? 5 })
              : t(kind === 'request' ? 'subs.offHintRequest' : 'subs.offHintOffer')}
        </span>
      </span>
    </button>
  )
}
