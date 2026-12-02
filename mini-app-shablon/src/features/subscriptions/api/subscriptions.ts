import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api'

export type SubscriptionKind = 'offer' | 'request'

export interface Subscription {
  id: string
  kind: SubscriptionKind
  from_region: string
  to_region: string
  /** ixtiyoriy tumanlar (xabar viloyat bo'yicha keladi) */
  from_district: string
  to_district: string
  created_at: string
}

export interface SubscriptionList {
  items: Subscription[]
  /** Bir foydalanuvchiga ruxsat etilgan eng ko'p obuna */
  max: number
}

export const subscriptionKeys = {
  all: ['subscriptions'] as const,
}

export const subscriptionsApi = {
  list: async (signal?: AbortSignal) => (await api.get<SubscriptionList>('/subscriptions', { signal })).data,
  create: async (dto: { kind: SubscriptionKind; from_region: string; to_region: string; from_district?: string; to_district?: string }) =>
    (await api.post<Subscription>('/subscriptions', dto)).data,
  remove: async (id: string) => {
    await api.delete(`/subscriptions/${id}`)
  },
}

export const subscriptionQueries = {
  list: () => queryOptions({ queryKey: subscriptionKeys.all, queryFn: ({ signal }) => subscriptionsApi.list(signal), staleTime: 60_000 }),
}

export const useSubscriptions = () => useQuery(subscriptionQueries.list())

export function useSubscribe() {
  const qc = useQueryClient()
  return useMutation({ mutationFn: subscriptionsApi.create, onSuccess: () => qc.invalidateQueries({ queryKey: subscriptionKeys.all }) })
}

export function useUnsubscribe() {
  const qc = useQueryClient()
  return useMutation({ mutationFn: subscriptionsApi.remove, onSuccess: () => qc.invalidateQueries({ queryKey: subscriptionKeys.all }) })
}

/** Berilgan yo'nalish uchun mavjud obuna (bo'lsa). */
export function findSubscription(list: SubscriptionList | undefined, kind: SubscriptionKind, from: string, to: string) {
  return list?.items.find((s) => s.kind === kind && s.from_region === from && s.to_region === to)
}
