/** Hamma env o'zgaruvchilar shu yerdan o'qiladi. To'g'ridan-to'g'ri import.meta.env ishlatma. */
export const env = {
  API_URL: import.meta.env.VITE_API_URL ?? 'http://localhost:8080/v1',
  /** `@` bilan yozilgan bo'lsa ham olib tashlanadi (aks holda "@@bot" chiqadi) */
  BOT_USERNAME: (import.meta.env.VITE_BOT_USERNAME ?? '').replace(/^@+/, ''),
  MOCK_TELEGRAM: import.meta.env.DEV && import.meta.env.VITE_MOCK_TELEGRAM === 'true',
  /** Mock rejimda backend'ga `tma dev:<id>` yuboriladi (backend'da telegram.dev_auth, faqat local). */
  MOCK_USER_ID: Number(import.meta.env.VITE_MOCK_USER_ID ?? 1) || 1,
  IS_DEV: import.meta.env.DEV,
} as const
