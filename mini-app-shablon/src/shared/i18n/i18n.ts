import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import { useLanguageStore } from '@/shared/store'
import { DEFAULT_LANGUAGE, SUPPORTED_LANGUAGES } from './config'
import { resources } from './locales'

i18n.use(initReactI18next).init({
  resources,
  // Boshlang'ich til store'dan (persist yoki Telegram language_code)
  lng: useLanguageStore.getState().language,
  fallbackLng: DEFAULT_LANGUAGE,
  supportedLngs: SUPPORTED_LANGUAGES,
  interpolation: { escapeValue: false }, // React o'zi escape qiladi
  returnNull: false,
})

// Store o'zgarsa i18n ham o'zgaradi — komponentlar faqat store bilan ishlaydi
useLanguageStore.subscribe((state) => {
  if (i18n.language !== state.language) void i18n.changeLanguage(state.language)
  document.documentElement.lang = state.language
})
document.documentElement.lang = i18n.language

export default i18n
