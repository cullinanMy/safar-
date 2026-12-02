import { useEffect } from 'react'
import { tg } from '@/shared/lib/telegram'

/** Saqlanmagan forma bo'lsa, yopishdan oldin tasdiq so'raydi. */
export function useClosingConfirmation(enabled: boolean) {
  useEffect(() => {
    const webApp = tg
    if (!webApp || !enabled) return
    webApp.enableClosingConfirmation()
    return () => webApp.disableClosingConfirmation()
  }, [enabled])
}
