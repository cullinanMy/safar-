import axios from 'axios'
import { env } from '@/shared/config'
import { getAuthToken } from '@/shared/lib/telegram'
import { useLanguageStore } from '@/shared/store'
import { toApiError } from './errors'

/**
 * Yagona axios instance. Feature'lar faqat shuni ishlatadi.
 * Har so'rovga Telegram initData va til qo'shiladi.
 */
export const api = axios.create({
  baseURL: env.API_URL,
  timeout: 15_000,
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.request.use((config) => {
  const token = getAuthToken()
  // Backend initData'ni bot token bilan tekshiradi (HMAC). Format: "tma <initData>"
  if (token) config.headers.Authorization = `tma ${token}`
  config.headers['Accept-Language'] = useLanguageStore.getState().language
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error) => Promise.reject(toApiError(error)),
)
