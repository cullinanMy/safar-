import { infiniteQueryOptions, queryOptions, useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api'
import { listingsKeys } from '@/features/listings'
import { supportKeys } from '@/features/support'
import {
  PAGE_SIZE,
  type AdminFeedback,
  type AdminListing,
  type AdminReport,
  type AdminVerification,
  type AdminInviter,
  type AdminNoShow,
  type AdminShares,
  type AdminFreeDrivers,
  type AdminUserDetail,
  type InboxMessage,
  type InboxThread,
  type AdminStats,
  type AdminUser,
  type Audience,
  type BroadcastStatus,
  type ListingAudience,
  type ListingFilter,
  type Paged,
  type SearchMiss,
  type SupportSettings,
  type UserFilter,
} from '../model/types'

const clean = (o: Record<string, string | number>) => Object.fromEntries(Object.entries(o).filter(([, v]) => v !== ''))

export const adminApi = {
  stats: async (signal?: AbortSignal) => (await api.get<AdminStats>('/admin/stats', { signal })).data,
  freeDrivers: async (signal?: AbortSignal) => (await api.get<AdminFreeDrivers>('/admin/free-drivers', { signal })).data,
  user: async (id: string, signal?: AbortSignal) => (await api.get<AdminUserDetail>(`/admin/users/${id}`, { signal })).data,
  inbox: async (signal?: AbortSignal) => (await api.get<{ items: InboxThread[]; unread: number }>('/admin/inbox', { signal })).data,
  inboxThread: async (telegramId: number, signal?: AbortSignal) => (await api.get<{ items: InboxMessage[] }>(`/admin/inbox/${telegramId}`, { signal })).data,
  inboxReply: async ({ telegramId, text }: { telegramId: number; text: string }) =>
    (await api.post<InboxMessage>(`/admin/inbox/${telegramId}/reply`, { text })).data,
  inboxMention: async ({ telegramId, name }: { telegramId: number; name: string }) => {
    await api.post(`/admin/inbox/${telegramId}/mention`, { name })
  },
  audience: async (id: string, signal?: AbortSignal) => (await api.get<ListingAudience>(`/admin/listings/${id}/audience`, { signal })).data,
  shares: async (signal?: AbortSignal) => (await api.get<AdminShares>('/admin/shares', { signal })).data,
  noShows: async (signal?: AbortSignal) => (await api.get<{ items: AdminNoShow[] }>('/admin/no-shows', { signal })).data.items,
  inviters: async (signal?: AbortSignal) => (await api.get<{ items: AdminInviter[] }>('/admin/referrals', { params: { limit: 10 }, signal })).data.items,
  users: async (f: UserFilter, page: number, signal?: AbortSignal) =>
    (
      await api.get<Paged<AdminUser>>('/admin/users', {
        params: clean({ role: f.role, search: f.search, blocked: f.blocked ? 'true' : '', page, limit: PAGE_SIZE }),
        signal,
      })
    ).data,
  setBlocked: async (id: string, blocked: boolean, reason = '') =>
    (await api.post<AdminUser>(`/admin/users/${id}/${blocked ? 'block' : 'unblock'}`, blocked ? { reason } : undefined)).data,
  listings: async (f: ListingFilter, page: number, signal?: AbortSignal) =>
    (await api.get<Paged<AdminListing>>('/admin/listings', { params: clean({ ...f, page, limit: PAGE_SIZE }), signal })).data,
  closeListing: async (id: string) => {
    await api.post(`/admin/listings/${id}/close`)
  },
  support: async (signal?: AbortSignal) => (await api.get<SupportSettings>('/admin/support', { signal })).data,
  saveSupport: async (dto: Omit<SupportSettings, 'network'>) => (await api.put<SupportSettings>('/admin/support', dto)).data,
  broadcast: async (audience: Audience, text: string) => (await api.post<BroadcastStatus>('/admin/broadcast', { audience, text })).data,
  broadcastMedia: async (audience: Audience, text: string, file: File) => {
    const form = new FormData()
    form.append('audience', audience)
    form.append('text', text)
    form.append('file', file)
    return (
      await api.post<BroadcastStatus>('/admin/broadcast/media', form, {
        timeout: 120_000,
        // axios FormData'ni JSON qilib yubormasligi uchun; boundary'ni brauzer qo'yadi
        headers: { 'Content-Type': 'multipart/form-data' },
      })
    ).data
  },
  feedback: async (rating: number, page: number, signal?: AbortSignal) =>
    (await api.get<Paged<AdminFeedback>>('/admin/feedback', { params: clean({ rating: rating || '', page, limit: PAGE_SIZE }), signal })).data,
  searchMisses: async (days: number, signal?: AbortSignal) =>
    (await api.get<{ items: SearchMiss[] }>('/admin/search-misses', { params: { days }, signal })).data.items,
  reports: async (status: 'open' | 'resolved', page: number, signal?: AbortSignal) =>
    (await api.get<Paged<AdminReport>>('/admin/reports', { params: { status, page, limit: PAGE_SIZE }, signal })).data,
  resolveReport: async (id: string) => {
    await api.post(`/admin/reports/${id}/resolve`)
  },
  verifications: async (status: 'pending' | 'approved' | 'rejected', page: number, signal?: AbortSignal) =>
    (await api.get<Paged<AdminVerification>>('/admin/verifications', { params: { status, page, limit: PAGE_SIZE }, signal })).data,
  /** Rasm Telegram'dan proxy orqali keladi; <img> uchun blob URL qilamiz (auth header kerak) */
  verificationPhoto: async (id: string, n: number, signal?: AbortSignal) => {
    const { data } = await api.get<Blob>(`/admin/verifications/${id}/photos/${n}`, { responseType: 'blob', signal })
    return URL.createObjectURL(data)
  },
  approveVerification: async (id: string) => {
    await api.post(`/admin/verifications/${id}/approve`, {})
  },
  rejectVerification: async (id: string, reason: string) => {
    await api.post(`/admin/verifications/${id}/reject`, { reason })
  },
  purgePhotos: async (profileId: string) => (await api.post<{ removed: number }>(`/admin/users/${profileId}/photos/purge`)).data,
  unverify: async (profileId: string) => {
    await api.post(`/admin/users/${profileId}/unverify`)
  },
  broadcastStatus: async (signal?: AbortSignal) => (await api.get<BroadcastStatus>('/admin/broadcast', { signal })).data,
}

export const adminKeys = {
  all: ['admin'] as const,
  stats: () => [...adminKeys.all, 'stats'] as const,
  inviters: () => [...adminKeys.all, 'inviters'] as const,
  noShows: () => [...adminKeys.all, 'no-shows'] as const,
  shares: () => [...adminKeys.all, 'shares'] as const,
  freeDrivers: () => [...adminKeys.all, 'free-drivers'] as const,
  users: (f: UserFilter) => [...adminKeys.all, 'users', f] as const,
  listings: (f: ListingFilter) => [...adminKeys.all, 'listings', f] as const,
  support: () => [...adminKeys.all, 'support'] as const,
  reports: (status: string) => [...adminKeys.all, 'reports', status] as const,
  verifications: (status: string) => [...adminKeys.all, 'verifications', status] as const,
  photo: (id: string, n: number) => [...adminKeys.all, 'photo', id, n] as const,
  broadcast: () => [...adminKeys.all, 'broadcast'] as const,
  feedback: (rating: number) => [...adminKeys.all, 'feedback', rating] as const,
  misses: (days: number) => [...adminKeys.all, 'misses', days] as const,
  user: (id: string) => [...adminKeys.all, 'user', id] as const,
  audience: (id: string) => [...adminKeys.all, 'audience', id] as const,
  inbox: () => [...adminKeys.all, 'inbox'] as const,
  inboxThread: (id: number) => [...adminKeys.all, 'inbox', id] as const,
}

const nextPage = (last: Paged<unknown>, pages: Paged<unknown>[]) => (pages.length * PAGE_SIZE < last.total ? pages.length + 1 : undefined)

export const adminQueries = {
  stats: () => queryOptions({ queryKey: adminKeys.stats(), queryFn: ({ signal }) => adminApi.stats(signal), staleTime: 30_000 }),
  freeDrivers: () => queryOptions({ queryKey: adminKeys.freeDrivers(), queryFn: ({ signal }) => adminApi.freeDrivers(signal), staleTime: 30_000 }),
  shares: () => queryOptions({ queryKey: adminKeys.shares(), queryFn: ({ signal }) => adminApi.shares(signal), staleTime: 60_000 }),
  noShows: () => queryOptions({ queryKey: adminKeys.noShows(), queryFn: ({ signal }) => adminApi.noShows(signal), staleTime: 60_000 }),
  inviters: () => queryOptions({ queryKey: adminKeys.inviters(), queryFn: ({ signal }) => adminApi.inviters(signal), staleTime: 60_000 }),
  users: (f: UserFilter) =>
    infiniteQueryOptions({
      queryKey: adminKeys.users(f),
      queryFn: ({ pageParam, signal }) => adminApi.users(f, pageParam, signal),
      initialPageParam: 1,
      getNextPageParam: nextPage,
    }),
  listings: (f: ListingFilter) =>
    infiniteQueryOptions({
      queryKey: adminKeys.listings(f),
      queryFn: ({ pageParam, signal }) => adminApi.listings(f, pageParam, signal),
      initialPageParam: 1,
      getNextPageParam: nextPage,
    }),
  feedback: (rating: number) =>
    infiniteQueryOptions({
      queryKey: adminKeys.feedback(rating),
      queryFn: ({ pageParam, signal }) => adminApi.feedback(rating, pageParam, signal),
      initialPageParam: 1,
      getNextPageParam: nextPage,
    }),
  support: () => queryOptions({ queryKey: adminKeys.support(), queryFn: ({ signal }) => adminApi.support(signal) }),
}

export const useAdminStats = () => useQuery(adminQueries.stats())
export const useAdminUser = (id: string) => useQuery({ queryKey: adminKeys.user(id), queryFn: ({ signal }) => adminApi.user(id, signal), staleTime: 15_000 })
/** Botga yozganlar ro'yxati; yangi xabar tez ko'rinsin — 30 s polling */
export const useAdminInbox = () =>
  useQuery({ queryKey: adminKeys.inbox(), queryFn: ({ signal }) => adminApi.inbox(signal), staleTime: 10_000, refetchInterval: 30_000 })
/** Bitta suhbat (backend ochilganda o'qilgan deb belgilaydi) */
export const useInboxThread = (telegramId: number | null) =>
  useQuery({
    queryKey: adminKeys.inboxThread(telegramId ?? 0),
    queryFn: ({ signal }) => adminApi.inboxThread(telegramId ?? 0, signal),
    enabled: telegramId !== null,
    staleTime: 0,
    refetchInterval: 15_000,
  })
/** Bot adminga odamning ismini tg://user?id= havola qilib yuboradi (username yo'q odamni Telegram'da ochish uchun) */
/** Eʼlonni kim körgan / kim bogʻlangan (sheet oçiq bölsa yuklanadi) */
export const useListingAudience = (id: string | null) =>
  useQuery({
    queryKey: adminKeys.audience(id ?? ''),
    queryFn: ({ signal }) => adminApi.audience(id ?? '', signal),
    enabled: Boolean(id),
    staleTime: 15_000,
  })
export const useInboxMention = () => useMutation({ mutationFn: adminApi.inboxMention })

export function useInboxReply() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: adminApi.inboxReply,
    onSuccess: (_, { telegramId }) => {
      void qc.invalidateQueries({ queryKey: adminKeys.inboxThread(telegramId) })
      void qc.invalidateQueries({ queryKey: adminKeys.inbox(), exact: true })
    },
  })
}
export const useAdminInviters = () => useQuery(adminQueries.inviters())
export const useAdminNoShows = () => useQuery(adminQueries.noShows())
export const useAdminShares = () => useQuery(adminQueries.shares())
export const useAdminFreeDrivers = () => useQuery(adminQueries.freeDrivers())
export const useAdminUsers = (f: UserFilter) => useInfiniteQuery(adminQueries.users(f))
export const useAdminListings = (f: ListingFilter) => useInfiniteQuery(adminQueries.listings(f))
export const useAdminSupport = () => useQuery(adminQueries.support())
export const useAdminReports = (status: 'open' | 'resolved') =>
  useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: adminKeys.reports(status),
      queryFn: ({ pageParam, signal }) => adminApi.reports(status, pageParam, signal),
      initialPageParam: 1,
      getNextPageParam: nextPage,
    }),
  )

export function useResolveReport() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => adminApi.resolveReport(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
  })
}

export const useAdminVerifications = (status: 'pending' | 'approved' | 'rejected') =>
  useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: adminKeys.verifications(status),
      queryFn: ({ pageParam, signal }) => adminApi.verifications(status, pageParam, signal),
      initialPageParam: 1,
      getNextPageParam: nextPage,
    }),
  )

export const useVerificationPhoto = (id: string, n: number, enabled: boolean) =>
  useQuery({ queryKey: adminKeys.photo(id, n), queryFn: ({ signal }) => adminApi.verificationPhoto(id, n, signal), enabled, staleTime: Infinity })

export function useReviewVerification() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, approve, reason }: { id: string; approve: boolean; reason?: string }) =>
      approve ? adminApi.approveVerification(id) : adminApi.rejectVerification(id, reason ?? ''),
    onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
  })
}

export const useAdminFeedback = (rating: number) => useInfiniteQuery(adminQueries.feedback(rating))
export const useSearchMisses = (days: number) =>
  useQuery({ queryKey: adminKeys.misses(days), queryFn: ({ signal }) => adminApi.searchMisses(days, signal), staleTime: 60_000 })

/** Yuborilayotganda har 1.5 soniyada holatni yangilaydi. */
export function useBroadcastStatus() {
  return useQuery({
    queryKey: adminKeys.broadcast(),
    queryFn: ({ signal }) => adminApi.broadcastStatus(signal),
    refetchInterval: (q) => (q.state.data?.running ? 1500 : false),
  })
}

export function useSetBlocked() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, blocked, reason }: { id: string; blocked: boolean; reason?: string }) => adminApi.setBlocked(id, blocked, reason),
    onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
  })
}

export function usePurgePhotos() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => adminApi.purgePhotos(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.all })
      void qc.invalidateQueries({ queryKey: listingsKeys.all })
    },
  })
}

export function useCloseListing() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => adminApi.closeListing(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.all })
      void qc.invalidateQueries({ queryKey: listingsKeys.all })
    },
  })
}

export function useSaveSupport() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: adminApi.saveSupport,
    onSuccess: (data) => {
      qc.setQueryData(adminKeys.support(), data)
      void qc.invalidateQueries({ queryKey: supportKeys.all })
    },
  })
}

export function useBroadcast() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ audience, text, file }: { audience: Audience; text: string; file?: File | null }) =>
      file ? adminApi.broadcastMedia(audience, text, file) : adminApi.broadcast(audience, text),
    onSuccess: (data) => qc.setQueryData(adminKeys.broadcast(), data),
  })
}
