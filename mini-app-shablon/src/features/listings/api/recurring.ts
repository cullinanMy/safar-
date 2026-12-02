import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api'
import type { CreateListingDto, ListingKind, RegionCode } from '../model/types'

/** Doimiy reys: bot har kuni kechqurun "Ertaga yurasizmi?" deb so'raydi. */
export interface RecurringTrip {
  id: string
  kind: ListingKind
  from_region: RegionCode
  from_district: string
  from_place: string
  to_region: RegionCode
  to_district: string
  to_place: string
  /** "HH:MM", Toshkent */
  depart_time: string
  /** Dushanba = 1 ... Yakshanba = 64 */
  weekdays: number
  seats: number
  price: number
  parcel: boolean
  active: boolean
  posted_for?: string
  created_at: string
}

export type CreateRecurringDto = Omit<CreateListingDto, 'departs_at'> & { depart_time: string; weekdays: number }

export const ALL_WEEKDAYS = 127
/** Dushanbadan boshlab: bit 0 = Du ... bit 6 = Ya */
export const weekdayBit = (i: number) => 1 << i

export const recurringKeys = {
  all: ['recurring'] as const,
}

export const recurringApi = {
  list: async (signal?: AbortSignal) => (await api.get<{ items: RecurringTrip[]; max: number }>('/recurring', { signal })).data,
  create: async (dto: CreateRecurringDto) => (await api.post<RecurringTrip>('/recurring', dto)).data,
  setActive: async (id: string, active: boolean) => (await api.post<RecurringTrip>(`/recurring/${id}/active`, { active })).data,
  remove: async (id: string) => {
    await api.delete(`/recurring/${id}`)
  },
}

export const recurringQueries = {
  list: () => queryOptions({ queryKey: recurringKeys.all, queryFn: ({ signal }) => recurringApi.list(signal), staleTime: 60_000 }),
}

export const useRecurringTrips = () => useQuery(recurringQueries.list())

export function useCreateRecurring() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: recurringApi.create,
    onSuccess: () => void qc.invalidateQueries({ queryKey: recurringKeys.all }),
  })
}

export function useRecurringActions() {
  const qc = useQueryClient()
  const refresh = () => void qc.invalidateQueries({ queryKey: recurringKeys.all })
  const setActive = useMutation({
    mutationFn: ({ id, active }: { id: string; active: boolean }) => recurringApi.setActive(id, active),
    onSuccess: refresh,
  })
  const remove = useMutation({ mutationFn: recurringApi.remove, onSuccess: refresh })
  return { setActive, remove }
}
