export const SUPPORTED_LANGUAGES = ['uz', 'uz-Cyrl', 'ru', 'en'] as const
export type Language = (typeof SUPPORTED_LANGUAGES)[number]

export const DEFAULT_LANGUAGE: Language = 'uz'

/** Til tanlash UI'da ko'rsatiladigan nomlar (har doim o'z tilida). */
export const LANGUAGE_LABELS: Record<Language, string> = {
  uz: 'Özbekça',
  'uz-Cyrl': 'Ўзбекча',
  ru: 'Русский',
  en: 'English',
}

/** Til tanlagichdagi qisqa nom. */
export const LANGUAGE_SHORT: Record<Language, string> = {
  uz: 'UZ',
  'uz-Cyrl': 'ЎЗ',
  ru: 'RU',
  en: 'EN',
}

/** Intl (sana, son, valyuta) uchun locale. */
export const INTL_LOCALES: Record<Language, string> = {
  uz: 'uz-UZ',
  'uz-Cyrl': 'uz-Cyrl-UZ',
  ru: 'ru-RU',
  en: 'en-US',
}

export function isSupportedLanguage(value: unknown): value is Language {
  return typeof value === 'string' && (SUPPORTED_LANGUAGES as readonly string[]).includes(value)
}
