import { queryOptions, useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api'

export interface SupportCard {
  enabled: boolean
  card_number: string
  /** Humo / Uzcard / Visa / Mastercard */
  network: string
  holder: string
  bank: string
  note: string
}

export const supportKeys = {
  all: ['support'] as const,
  card: () => [...supportKeys.all, 'card'] as const,
}

export const supportQueries = {
  card: () =>
    queryOptions({
      queryKey: supportKeys.card(),
      queryFn: async ({ signal }) => (await api.get<SupportCard>('/support', { signal })).data,
      staleTime: 30 * 60 * 1000,
      retry: 1,
    }),
}

export function useSupportCard() {
  return useQuery(supportQueries.card())
}

/** 9860170104899548 -> 9860 1701 0489 9548 */
export function formatCardNumber(digits: string) {
  return digits.replace(/\D/g, '').replace(/(\d{4})(?=\d)/g, '$1 ')
}
