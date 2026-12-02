import { infiniteQueryOptions, useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api'

export type NotificationKind = 'match' | 'subscription' | 'contact' | 'followup' | 'rating' | 'verification' | 'broadcast' | 'blocked' | 'referral'

export interface AppNotification {
  id: string
  kind: NotificationKind
  title: string
  body: string
  /** Ilova ichidagi yo'l ('/listings/<id>'); bo'sh — ochiladigan joy yo'q */
  url: string
  read: boolean
  created_at: string
}

interface NotificationPage {
  items: AppNotification[]
  unread: number
}

const PAGE = 30

export const notificationKeys = {
  all: ['notifications'] as const,
  list: () => [...notificationKeys.all, 'list'] as const,
  unread: () => [...notificationKeys.all, 'unread'] as const,
}

export const notificationsApi = {
  list: async (page: number, signal?: AbortSignal) =>
    (await api.get<NotificationPage>('/notifications', { params: { page, limit: PAGE }, signal })).data,
  unread: async (signal?: AbortSignal) => (await api.get<{ unread: number }>('/notifications/unread', { signal })).data.unread,
  read: async (id: string) => {
    await api.post(`/notifications/${id}/read`)
  },
  readAll: async () => {
    await api.post('/notifications/read-all')
  },
}

/** Qo'ng'iroqcha ustidagi son: har 45 soniyada va ilova fokusga qaytganda yangilanadi. */
export function useUnreadCount(enabled = true) {
  return useQuery({
    queryKey: notificationKeys.unread(),
    queryFn: ({ signal }) => notificationsApi.unread(signal),
    enabled,
    staleTime: 20_000,
    refetchInterval: 45_000,
    refetchOnWindowFocus: true,
  })
}

export const useNotifications = () =>
  useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: notificationKeys.list(),
      queryFn: ({ pageParam, signal }) => notificationsApi.list(pageParam, signal),
      initialPageParam: 1,
      getNextPageParam: (last, pages) => (last.items.length === PAGE ? pages.length + 1 : undefined),
      staleTime: 10_000,
    }),
  )

export function useMarkRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: notificationsApi.read,
    onSuccess: () => qc.invalidateQueries({ queryKey: notificationKeys.all }),
  })
}

export function useMarkAllRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: notificationsApi.readAll,
    onSuccess: () => qc.invalidateQueries({ queryKey: notificationKeys.all }),
  })
}
