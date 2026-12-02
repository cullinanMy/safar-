import { AxiosError } from 'axios'

/** Butun app bo'ylab yagona xato formati. UI faqat shu bilan ishlaydi. */
export class ApiError extends Error {
  readonly status: number
  readonly data: unknown

  constructor(message: string, status: number, data?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.data = data
  }

  get isUnauthorized() {
    return this.status === 401
  }

  /**
   * Backend (Huma) xato formati: { title, status, detail, errors[] }.
   * Safar API `detail`ga barqaror kod yozadi: phone_required, driver_only, ...
   * UI shu kod bo'yicha tarjima tanlaydi.
   */
  get code(): string | undefined {
    const detail = (this.data as { detail?: unknown } | undefined)?.detail
    return typeof detail === 'string' ? detail : undefined
  }

  /** Validatsiya xatosidagi maydon: "body.seats" -> "seats" */
  get field(): string | undefined {
    const errors = (this.data as { errors?: { location?: string }[] } | undefined)?.errors
    return errors?.[0]?.location?.split('.').pop()
  }

  get isClientError() {
    return this.status >= 400 && this.status < 500
  }
}

export function toApiError(error: unknown): ApiError {
  if (error instanceof ApiError) return error
  if (error instanceof AxiosError) {
    const status = error.response?.status ?? 0
    const data = error.response?.data as { message?: string; detail?: string } | undefined
    return new ApiError(data?.message ?? data?.detail ?? error.message, status, data)
  }
  if (error instanceof Error) return new ApiError(error.message, 0)
  return new ApiError('Unknown error', 0)
}
