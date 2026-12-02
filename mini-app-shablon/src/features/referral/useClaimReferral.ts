import { useEffect } from 'react'
import { referralApi } from './api/referral'

const STORAGE_KEY = 'safar-ref'

/** Bot do'st havolasi bilan ilovani `?ref=<kod>` bilan ochadi — kodni bir marta serverga yuboramiz. */
function takeRefCode(): string | null {
  try {
    const fromUrl = new URLSearchParams(window.location.search).get('ref')
    if (fromUrl && /^[a-z0-9]{4,16}$/.test(fromUrl)) {
      sessionStorage.setItem(STORAGE_KEY, fromUrl)
      return fromUrl
    }
    return sessionStorage.getItem(STORAGE_KEY)
  } catch {
    return null
  }
}

/**
 * Ilova ochilganda chaqiriladi. Server o'zi tekshiradi: faqat yangi foydalanuvchi,
 * o'z kodi emas, bir marta. Xato bo'lsa jim (foydalanuvchiga ko'rsatilmaydi).
 */
export function useClaimReferral(enabled: boolean) {
  useEffect(() => {
    if (!enabled) return
    const code = takeRefCode()
    if (!code) return
    referralApi
      .claim(code)
      .catch(() => undefined)
      .finally(() => {
        try {
          sessionStorage.removeItem(STORAGE_KEY)
        } catch {
          /* private mode */
        }
      })
  }, [enabled])
}
