import { useCallback } from 'react'
import { useTranslation } from 'react-i18next'
import { ApiError } from '@/shared/api'
import type { TranslationSchema } from '@/shared/i18n/locales/uz'

type ApiErrorCode = keyof TranslationSchema['apiErrors']

/**
 * Backend xato kodini (detail) tarjima qilingan matnga aylantiradi.
 * @example const errorText = useErrorMessage(); toast(errorText(error))
 */
export function useErrorMessage() {
  const { t, i18n } = useTranslation()
  return useCallback(
    (error: unknown): string => {
      if (error instanceof ApiError) {
        if (error.isUnauthorized) return t('apiErrors.unauthorized')
        const key = `apiErrors.${error.code}`
        if (error.code && i18n.exists(key)) return t(key as `apiErrors.${ApiErrorCode}`)
      }
      return t('common.error')
    },
    [t, i18n],
  )
}
