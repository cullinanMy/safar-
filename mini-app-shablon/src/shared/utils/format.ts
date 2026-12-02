import { INTL_LOCALES, type Language } from '@/shared/i18n/config'
import { latinToCyrillic } from '@/shared/i18n/translit'
import { useLanguageStore } from '@/shared/store'

const locale = (lang?: Language) => INTL_LOCALES[lang ?? useLanguageStore.getState().language]

export function formatNumber(value: number, lang?: Language) {
  return new Intl.NumberFormat(locale(lang)).format(value)
}

/** @example formatPrice(150000) -> "150 000 so'm" */
export function formatPrice(value: number, currency = 'UZS', lang?: Language) {
  return new Intl.NumberFormat(locale(lang), {
    style: 'currency',
    currency,
    maximumFractionDigits: 0,
  }).format(value)
}

export function formatDate(
  date: Date | string | number,
  options: Intl.DateTimeFormatOptions = { day: '2-digit', month: 'long', year: 'numeric' },
  lang?: Language,
) {
  return new Intl.DateTimeFormat(locale(lang), options).format(new Date(date))
}

/** +998901234567 -> +998 90 123 45 67 */
export function formatPhone(phone: string) {
  const d = phone.replace(/\D/g, '')
  if (d.length !== 12) return phone
  return `+${d.slice(0, 3)} ${d.slice(3, 5)} ${d.slice(5, 8)} ${d.slice(8, 10)} ${d.slice(10)}`
}

/** Telefon raqamni faqat raqam va + bilan qoldiradi: "+998 90 123" -> "+99890123" (tel: havola uchun) */
export function phoneHref(phone: string) {
  return `tel:${phone.replace(/[^\d+]/g, '')}`
}

/** Brauzerning mahalliy vaqtida YYYY-MM-DD (input[type=date] va API uchun). */
export function toDateInput(date: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

/** Mahalliy vaqtda HH:mm (input[type=time] uchun). */
export function toTimeInput(date: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function addDays(date: Date, days: number) {
  const d = new Date(date)
  d.setDate(d.getDate() + days)
  return d
}

// Brauzerlarda (ayniqsa Android WebView) o'zbekcha Intl ma'lumoti ko'pincha yo'q — oy va kun nomlari shu yerda.
const UZ_MONTHS = ['yanvar', 'fevral', 'mart', 'aprel', 'may', 'iyun', 'iyul', 'avgust', 'sentabr', 'oktabr', 'noyabr', 'dekabr']
const UZ_WEEKDAYS_LONG = ['yakşanba', 'duşanba', 'seşanba', 'çorşanba', 'payşanba', 'juma', 'şanba']
const UZ_WEEKDAYS_SHORT = ['ya', 'du', 'se', 'ço', 'pa', 'ju', 'şa']

/**
 * Kun va oy: uz — "payşanba, 8-noyabr", ru — "четверг, 8 ноября", en — "Thursday, November 8".
 * @param weekday hafta kuni: 'long' | 'short' | false
 */
export function formatDay(date: Date | string | number, weekday: 'long' | 'short' | false = 'long', lang?: Language) {
  const d = new Date(date)
  const language = lang ?? useLanguageStore.getState().language
  if (language === 'uz' || language === 'uz-Cyrl') {
    const names = weekday === 'short' ? UZ_WEEKDAYS_SHORT : UZ_WEEKDAYS_LONG
    const text = `${weekday ? `${names[d.getDay()]}, ` : ''}${d.getDate()}-${UZ_MONTHS[d.getMonth()]}`
    return language === 'uz-Cyrl' ? latinToCyrillic(text) : text
  }
  return new Intl.DateTimeFormat(INTL_LOCALES[language], {
    ...(weekday && { weekday }),
    day: 'numeric',
    month: 'long',
  }).format(d)
}
