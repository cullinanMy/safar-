import { useSyncExternalStore } from 'react'
import { tg } from '@/shared/lib/telegram'

const darkQuery = window.matchMedia('(prefers-color-scheme: dark)')

function subscribe(cb: () => void) {
  const webApp = tg
  if (webApp) {
    webApp.onEvent('themeChanged', cb)
    return () => webApp.offEvent('themeChanged', cb)
  }
  darkQuery.addEventListener('change', cb)
  return () => darkQuery.removeEventListener('change', cb)
}

function getSnapshot(): 'light' | 'dark' {
  if (tg?.initData) return tg.colorScheme
  return darkQuery.matches ? 'dark' : 'light'
}

/** Telegram ichida — Telegram mavzusi, brauzerda — OS mavzusi. Reaktiv. */
export function useTelegramColorScheme() {
  return useSyncExternalStore(subscribe, getSnapshot)
}
