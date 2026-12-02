import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { isTelegram, openPhone, showAlert } from '@/shared/lib/telegram'

/**
 * Ilova bo'ylab bitta tinglovchi: `tel:` havola bosilsa — platformaga mos yo'l bilan dialerga (`openPhone`).
 * Telegram oynasi qo'ng'iroqni ochmasa — raqam buferga nusxalanadi va qisqa ko'rsatma chiqadi.
 */
export function usePhoneLinks() {
  const { t } = useTranslation()
  useEffect(() => {
    if (!isTelegram) return
    const onClick = (e: MouseEvent) => {
      if (e.defaultPrevented || e.button !== 0) return
      const a = (e.target as Element | null)?.closest?.('a[href^="tel:"]')
      if (!(a instanceof HTMLAnchorElement)) return
      e.preventDefault()
      openPhone(a.href, (phone) => {
        navigator.clipboard?.writeText(phone).catch(() => undefined)
        void showAlert(t('common.callStuck', { phone }))
      })
    }
    document.addEventListener('click', onClick)
    return () => document.removeEventListener('click', onClick)
  }, [t])
}
