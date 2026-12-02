import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api'
import type { RegionCode } from '@/shared/config'

/** "Hozir bo'shman": yo'nalishsiz bo'sh haydovchi */
export interface Availability {
  region: RegionCode
  district: string
  seats: number
  until: string
}

export interface AvailableDriver {
  profile_id: string
  first_name: string
  phone: string
  username: string
  car_brand: string
  car_model: string
  gender: '' | 'male' | 'female'
  verified: boolean
  avatar_url: string
  rating: number
  rating_count: number
  district: string
  seats: number
  until: string
}

export const availabilityKeys = {
  mine: ['availability', 'mine'] as const,
  region: (region: string) => ['availability', 'region', region] as const,
}

export const availabilityApi = {
  mine: async (signal?: AbortSignal) => (await api.get<{ active: boolean; item?: Availability; max_hours: number }>('/me/availability', { signal })).data,
  set: async (dto: { region: RegionCode; district?: string; seats: number; hours: number }) =>
    (await api.post<{ active: boolean; item?: Availability }>('/me/availability', dto)).data,
  clear: async () => {
    await api.delete('/me/availability')
  },
  inRegion: async (region: string, signal?: AbortSignal) =>
    (await api.get<{ items: AvailableDriver[] }>('/available-drivers', { params: { region }, signal })).data.items,
}

export const useMyAvailability = () =>
  useQuery(queryOptions({ queryKey: availabilityKeys.mine, queryFn: ({ signal }) => availabilityApi.mine(signal), staleTime: 30_000 }))

export const useAvailableDrivers = (region: string) =>
  useQuery(
    queryOptions({
      queryKey: availabilityKeys.region(region),
      queryFn: ({ signal }) => availabilityApi.inRegion(region, signal),
      staleTime: 30_000,
      enabled: region !== '',
    }),
  )

export function useAvailabilityActions() {
  const qc = useQueryClient()
  const refresh = () => void qc.invalidateQueries({ queryKey: ['availability'] })
  return {
    set: useMutation({ mutationFn: availabilityApi.set, onSuccess: refresh }),
    clear: useMutation({ mutationFn: availabilityApi.clear, onSuccess: refresh }),
  }
}
