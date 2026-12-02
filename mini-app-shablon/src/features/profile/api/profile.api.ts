import { api } from '@/shared/api'
import type { Photo, Profile, PublicProfile, UpdateProfileDto, VerificationState } from '../model/types'

export const profileApi = {
  getMe: async (signal?: AbortSignal) => {
    const { data } = await api.get<Profile>('/me', { signal })
    return data
  },

  verification: async (signal?: AbortSignal) => (await api.get<VerificationState>('/me/verification', { signal })).data,
  uploadVerificationPhoto: async (file: Blob) => {
    const form = new FormData()
    form.append('file', file, 'document.jpg')
    return (await api.post<VerificationState>('/me/verification/photos', form, {
      timeout: 60_000,
      headers: { 'Content-Type': 'multipart/form-data' },
    })).data
  },
  removeVerificationPhoto: async (n: number) => (await api.delete<VerificationState>(`/me/verification/photos/${n}`)).data,
  submitVerification: async () => (await api.post<VerificationState>('/me/verification/submit')).data,
  /** Rasm auth header bilan keladi — <img> uchun blob URL */
  verificationPhoto: async (n: number, signal?: AbortSignal) => {
    const { data } = await api.get<Blob>(`/me/verification/photos/${n}`, { responseType: 'blob', signal })
    return URL.createObjectURL(data)
  },

  publicProfile: async (id: string, signal?: AbortSignal) => (await api.get<PublicProfile>(`/profiles/${id}`, { signal })).data,
  photos: async (signal?: AbortSignal) => (await api.get<{ items: Photo[]; max_car: number }>('/me/photos', { signal })).data,
  uploadPhoto: async ({ kind, file }: { kind: 'avatar' | 'car'; file: Blob }) => {
    const form = new FormData()
    form.append('file', file, 'photo.jpg')
    return (await api.post<Photo>(`/me/photos/${kind}`, form, { timeout: 60_000, headers: { 'Content-Type': 'multipart/form-data' } })).data
  },
  deletePhoto: async (id: string) => {
    await api.delete(`/me/photos/${id}`)
  },

  updateMe: async (dto: UpdateProfileDto) => {
    const { data } = await api.put<Profile>('/me', dto)
    return data
  },
}
