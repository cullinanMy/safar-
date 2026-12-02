import { useLanguageStore } from '@/shared/store'

/** Tilni o'qish/o'zgartirish. Tarjima uchun react-i18next'ning useTranslation ishlatiladi. */
export function useLanguage() {
  const language = useLanguageStore((s) => s.language)
  const setLanguage = useLanguageStore((s) => s.setLanguage)
  return { language, setLanguage }
}
