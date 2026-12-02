import { en } from './en'
import { ru } from './ru'
import { uz } from './uz'
import { uzCyrl } from './uz-cyrl'

export const resources = {
  uz: { translation: uz },
  'uz-Cyrl': { translation: uzCyrl },
  ru: { translation: ru },
  en: { translation: en },
} as const
