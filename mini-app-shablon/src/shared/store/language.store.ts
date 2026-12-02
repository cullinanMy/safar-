import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import { DEFAULT_LANGUAGE, isSupportedLanguage, type Language } from '@/shared/i18n/config'
import { getTelegramUser } from '@/shared/lib/telegram'

/** Birinchi kirishda Telegram tilidan, keyin foydalanuvchi tanlovidan. */
function detectLanguage(): Language {
  const code = getTelegramUser()?.language_code
  return isSupportedLanguage(code) ? code : DEFAULT_LANGUAGE
}

interface LanguageState {
  language: Language
  setLanguage: (language: Language) => void
}

export const useLanguageStore = create<LanguageState>()(
  persist(
    (set) => ({
      language: detectLanguage(),
      setLanguage: (language) => set({ language }),
    }),
    { name: 'app-language' },
  ),
)
