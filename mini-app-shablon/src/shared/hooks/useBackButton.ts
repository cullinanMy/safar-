import { useEffect, useEffectEvent } from 'react'
import { tg } from '@/shared/lib/telegram'

/**
 * Telegram'ning native "Orqaga" tugmasi.
 * @example useBackButton(() => navigate(-1), location.pathname !== '/')
 */
export function useBackButton(onBack: () => void, visible = true) {
  const handleClick = useEffectEvent(onBack)

  useEffect(() => {
    const button = tg?.BackButton
    if (!button || !visible) return

    const listener = () => handleClick()
    button.onClick(listener).show()
    return () => {
      button.offClick(listener).hide()
    }
  }, [visible])
}
