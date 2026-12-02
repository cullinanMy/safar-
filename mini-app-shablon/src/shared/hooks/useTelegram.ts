import { useMemo } from 'react'
import { getStartParam, getTelegramUser, isTelegram, tg } from '@/shared/lib/telegram'

/** Telegram ma'lumotlariga bitta joydan kirish. */
export function useTelegram() {
  return useMemo(
    () => ({
      tg,
      isTelegram,
      user: getTelegramUser(),
      startParam: getStartParam(),
      platform: tg?.platform ?? 'unknown',
      version: tg?.version ?? '0',
    }),
    [],
  )
}
