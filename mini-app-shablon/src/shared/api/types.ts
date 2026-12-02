/** Backend bilan kelishilgan umumiy javob formatlari. Loyihaga moslab o'zgartir. */

export interface PaginatedResponse<T> {
  items: T[]
  total: number
  page: number
  limit: number
}

export interface PaginationParams {
  page?: number
  limit?: number
}
