import { queryOptions, useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api'

export interface ReferralSummary {
  code: string
  /** t.me/<bot>?start=r_<code>; bo'sh — bot username noma'lum */
  link: string
  invited: number
}

export const referralKeys = {
  all: ['referral'] as const,
}

export const referralApi = {
  get: async (signal?: AbortSignal) => (await api.get<ReferralSummary>('/me/referral', { signal })).data,
  claim: async (code: string) => (await api.post<{ claimed: boolean }>('/me/referral/claim', { code })).data,
}

export const referralQueries = {
  summary: () => queryOptions({ queryKey: referralKeys.all, queryFn: ({ signal }) => referralApi.get(signal), staleTime: 60_000 }),
}

export const useReferral = () => useQuery(referralQueries.summary())
