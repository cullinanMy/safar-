import { env } from '@/shared/config'
import type { TelegramUser } from './types'

/** SDK obyekti. index.html dagi script yuklanmasa undefined bo'ladi. */
export const tg = window.Telegram?.WebApp

/** Haqiqatan Telegram ichida ochilganmi (initData faqat Telegram beradi). */
export const isTelegram = Boolean(tg?.initData)

const MOCK_USER: TelegramUser = {
  id: env.MOCK_USER_ID,
  first_name: 'Dev',
  last_name: 'User',
  username: 'dev_user',
  language_code: 'uz',
}

/** App ishga tushganda bir marta chaqiriladi (main.tsx). */
export function initTelegram() {
  if (!tg) return
  tg.ready()
  tg.expand()
  if (tg.isVersionAtLeast('7.7')) tg.disableVerticalSwipes?.()
}

/** Backend'ga yuboriladigan imzolangan satr. Backend uni tekshirishi SHART. */
export function getInitData(): string {
  return tg?.initData ?? ''
}

/**
 * Authorization qiymati: Telegram ichida imzolangan initData,
 * dev mock rejimida `dev:<id>` (backend faqat local'da qabul qiladi).
 */
export function getAuthToken(): string {
  const initData = getInitData()
  if (initData) return initData
  return env.MOCK_TELEGRAM ? `dev:${env.MOCK_USER_ID}` : ''
}

export function getTelegramUser(): TelegramUser | undefined {
  return tg?.initDataUnsafe.user ?? (env.MOCK_TELEGRAM ? MOCK_USER : undefined)
}

/** Deep link: t.me/bot/app?startapp=XXX -> "XXX" */
export function getStartParam(): string | undefined {
  return tg?.initDataUnsafe.start_param
}

export function supports(version: string): boolean {
  return Boolean(tg?.isVersionAtLeast(version))
}

/**
 * Telegram'dan foydalanuvchi telefon raqamini so'raydi (6.9+).
 * Raqam faqat formani to'ldirish uchun — backend baribir tekshiradi.
 * Qo'llanmasa yoki rad etilsa null.
 */
export function requestPhone(): Promise<string | null> {
  return new Promise((resolve) => {
    if (!tg?.requestContact || !supports('6.9')) return resolve(null)
    tg.requestContact((shared, result) => {
      const phone = result?.responseUnsafe?.contact?.phone_number
      resolve(shared && phone ? phone : null)
    })
  })
}

export function canRequestPhone(): boolean {
  return Boolean(tg?.requestContact && supports('6.9'))
}

/** Telegram ichida t.me havolasini ochadi, brauzerda yangi tabda. */
export function openTelegramProfile(username: string) {
  openTelegramLink(`https://t.me/${username}`)
}

/**
 * Telegram'da odamni ID bo'yicha ochish (username ham, telefon ham bo'lmaganda): `tg://user?id=`.
 * `openTelegramLink` faqat t.me ni qabul qiladi, shuning uchun tizim havolasi sifatida ochamiz
 * (iOS Telegram — faqat yangi oyna orqali). Ochilishi odamning maxfiylik sozlamasiga bog'liq.
 */
export function openTelegramUserById(id: number) {
  const url = `tg://user?id=${id}`
  if (isApple()) window.open(url, '_blank')
  else window.location.href = url
}

/** Istalgan t.me havolasi (bot deep link va h.k.). */
export function openTelegramLink(url: string) {
  if (tg?.initData) tg.openTelegramLink(url)
  else window.open(url, '_blank', 'noopener')
}

/**
 * Foydalanuvchi joylashuvi: avval Telegram LocationManager (8.0+), bo'lmasa brauzer GPS.
 * Rad etilsa yoki aniqlanmasa null.
 */
export function getCurrentLocation(): Promise<{ lat: number; lng: number } | null> {
  const lm = tg?.LocationManager
  if (lm && tg?.initData) {
    return new Promise((resolve) => {
      const ask = () =>
        lm.getLocation((data) => {
          if (data) resolve({ lat: data.latitude, lng: data.longitude })
          else resolve(browserLocation())
        })
      try {
        if (lm.isInited) ask()
        else lm.init(ask)
      } catch {
        resolve(browserLocation())
      }
    })
  }
  return browserLocation()
}

function browserLocation(): Promise<{ lat: number; lng: number } | null> {
  if (!navigator.geolocation) return Promise.resolve(null)
  return new Promise((resolve) => {
    navigator.geolocation.getCurrentPosition(
      (pos) => resolve({ lat: pos.coords.latitude, lng: pos.coords.longitude }),
      () => resolve(null),
      { enableHighAccuracy: true, timeout: 12_000, maximumAge: 60_000 },
    )
  })
}

/** Tashqi havola (xarita va h.k.): Telegram ichida tizim brauzerida, aks holda yangi tabda. */
export function openExternal(url: string) {
  if (tg?.initData) tg.openLink(url)
  else window.open(url, '_blank', 'noopener')
}

/**
 * Qo'ng'iroq. Platformaga qarab:
 *  - Android: `openLink(tel:)` — tizim dialeri ochiladi.
 *  - iOS: Telegram oynasi tel: ni faqat YANGI OYNA (`target=_blank` / `window.open`) orqali tizimga uzatadi —
 *    oddiy navigatsiya ham, `openLink` ham (faqat http/https) jim turadi.
 * Hech biri ishlamasa (1.5 s ichida ilova fonga o'tmasa) — raqam nusxalanadi va foydalanuvchiga aytiladi.
 */
export function openPhone(telHref: string, onStuck?: (phone: string) => void) {
  const phone = decodeURIComponent(telHref.replace(/^tel:/i, ''))
  let left = false
  const gone = () => {
    left = true
  }
  window.addEventListener('blur', gone, { once: true })
  document.addEventListener('visibilitychange', gone, { once: true })
  window.addEventListener('pagehide', gone, { once: true })
  if (isApple()) {
    window.open(telHref, '_blank')
  } else if (tg?.initData) {
    try {
      tg.openLink(telHref)
    } catch {
      window.location.href = telHref
    }
  } else {
    window.location.href = telHref
  }
  // iOS: "Call …?" so'rovi tizim oynasi — sahifa fonga o'tmaydi, shuning uchun "ochilmadi" deb bo'lmaydi; zaxira yo'q
  if (!onStuck || isApple()) return
  window.setTimeout(() => {
    window.removeEventListener('blur', gone)
    document.removeEventListener('visibilitychange', gone)
    window.removeEventListener('pagehide', gone)
    if (!left && document.visibilityState === 'visible') onStuck(phone)
  }, 1500)
}

/** iOS / macOS Telegram: tel: faqat yangi oyna orqali ochiladi. */
export function isApple(): boolean {
  return tg?.platform === 'ios' || tg?.platform === 'macos'
}

/** Telegram ichida native alert, brauzerda window.alert. */
export function showAlert(message: string): Promise<void> {
  return new Promise((resolve) => {
    if (tg?.initData) tg.showAlert(message, () => resolve())
    else {
      window.alert(message)
      resolve()
    }
  })
}

/** Telegram ichida native tasdiq oynasi, brauzerda window.confirm. */
export function showConfirm(message: string): Promise<boolean> {
  return new Promise((resolve) => {
    if (tg?.initData) tg.showConfirm(message, (ok) => resolve(Boolean(ok)))
    else resolve(window.confirm(message))
  })
}
