import { useEffect, useEffectEvent } from 'react'
import { tg } from '@/shared/lib/telegram'

interface MainButtonOptions {
  text: string
  onClick: () => void
  visible?: boolean
  disabled?: boolean
  loading?: boolean
  color?: string
  textColor?: string
}

/**
 * Telegram'ning pastki asosiy tugmasi. Komponent unmount bo'lsa yashiriladi.
 * @example useMainButton({ text: t('common.save'), onClick: submit, loading: isPending })
 */
export function useMainButton({
  text,
  onClick,
  visible = true,
  disabled = false,
  loading = false,
  color,
  textColor,
}: MainButtonOptions) {
  const handleClick = useEffectEvent(onClick)

  useEffect(() => {
    const button = tg?.MainButton
    if (!button) return
    const listener = () => handleClick()
    button.onClick(listener)
    return () => {
      button.offClick(listener).hide()
    }
  }, [])

  useEffect(() => {
    const button = tg?.MainButton
    if (!button) return
    button.setParams({
      text,
      is_visible: visible,
      is_active: !disabled && !loading,
      ...(color && { color }),
      ...(textColor && { text_color: textColor }),
    })
    if (loading) button.showProgress(false)
    else button.hideProgress()
  }, [text, visible, disabled, loading, color, textColor])
}
