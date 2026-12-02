import { useLayoutEffect, type ReactNode } from 'react'
import { useTheme } from '@/shared/hooks'
import { isTelegram, supports, tg } from '@/shared/lib/telegram'

/** <html data-theme> ni boshqaradi va Telegram header/fon rangini brend fon rangiga moslaydi. */
export function ThemeProvider({ children }: { children: ReactNode }) {
  const { mode, theme } = useTheme()

  useLayoutEffect(() => {
    const root = document.documentElement
    root.dataset.theme = theme
    // Brend palitrasi ishlatiladi; Telegram'dan faqat yorug'/qorong'i rejim olinadi
    delete root.dataset.tgTheme

    if (tg && isTelegram && supports('6.1')) {
      const bg = getComputedStyle(root).getPropertyValue('--color-bg').trim()
      if (bg.startsWith('#')) {
        tg.setHeaderColor(bg)
        tg.setBackgroundColor(bg)
      }
    }
  }, [mode, theme])

  return children
}
