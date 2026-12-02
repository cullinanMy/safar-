import { useMemo } from 'react'
import { tg } from '@/shared/lib/telegram'

/** Tebranish (vibro) feedback. Telegram'dan tashqarida hech narsa qilmaydi. */
export function useHaptic() {
  return useMemo(() => {
    const haptic = tg?.initData ? tg.HapticFeedback : undefined
    return {
      impact: (style: 'light' | 'medium' | 'heavy' | 'rigid' | 'soft' = 'light') =>
        haptic?.impactOccurred(style),
      success: () => haptic?.notificationOccurred('success'),
      error: () => haptic?.notificationOccurred('error'),
      warning: () => haptic?.notificationOccurred('warning'),
      selection: () => haptic?.selectionChanged(),
    }
  }, [])
}
