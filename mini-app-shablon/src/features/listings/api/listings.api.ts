import { api } from '@/shared/api'
import type { CloseReason, Counterpart, CreateListingDto, Listing, ListingAudience, ListingPage, ListingSearchParams, ReportReason } from '../model/types'

export const PAGE_SIZE = 20

/** Faqat HTTP so'rovlar. React yo'q, hook yo'q. */
export const listingsApi = {
  search: async (params: ListingSearchParams, page: number, signal?: AbortSignal) => {
    const { data } = await api.get<ListingPage>('/listings', {
      params: { ...params, page, limit: PAGE_SIZE },
      signal,
    })
    return data
  },

  getById: async (id: string, signal?: AbortSignal) => {
    const { data } = await api.get<Listing>(`/listings/${id}`, { signal })
    return data
  },

  mine: async (signal?: AbortSignal) => {
    const { data } = await api.get<{ items: Listing[] }>('/me/listings', { signal })
    return data.items
  },

  create: async (dto: CreateListingDto) => {
    const { data } = await api.post<Listing>('/listings', dto)
    return data
  },

  /** Qo'ng'iroq/yozish bosilganda — keyin "kim bilan ketdingiz?" uchun */
  contact: async (id: string) => {
    await api.post(`/listings/${id}/contact`)
  },
  counterparts: async (id: string) => (await api.get<{ items: Counterpart[] }>(`/listings/${id}/counterparts`)).data.items,
  /** Faqat egasiga: özining eʼlonini kim kördi / kim boğlandi */
  audience: async (id: string, signal?: AbortSignal) => (await api.get<ListingAudience>(`/listings/${id}/audience`, { signal })).data,
  /** Eʼlon oçildi — admin «Kim kördi» uçun (egasi va adminlar backendda hisobga olinmaydi) */
  view: async (id: string) => {
    await api.post(`/listings/${id}/view`)
  },
  share: async (id: string) => {
    await api.post(`/listings/${id}/share`)
  },
  rate: async (dto: { to_profile_id: string; listing_id: string; stars: number; tags?: string[] }) =>
    (await api.post<{ id: string; rating: number; rating_count: number }>('/ratings', dto)).data,
  report: async (dto: { listing_id?: string; target_id?: string; reason: ReportReason; comment?: string }) =>
    (await api.post<{ id: string }>('/reports', dto)).data,
  close: async (id: string, reason: CloseReason) => {
    const { data } = await api.post<Listing>(`/listings/${id}/close`, { reason })
    return data
  },
}
