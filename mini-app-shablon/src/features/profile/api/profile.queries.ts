import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { UpdateProfileDto, VerificationState, Profile } from '../model/types'
import { profileApi } from './profile.api'

export const profileKeys = {
  all: ['profile'] as const,
  me: () => [...profileKeys.all, 'me'] as const,
  verification: () => [...profileKeys.all, 'verification'] as const,
  photos: () => [...profileKeys.all, 'photos'] as const,
}

export const profileQueries = {
  // Profil kam o'zgaradi va faqat shu foydalanuvchi o'zgartiradi
  me: () =>
    queryOptions({
      queryKey: profileKeys.me(),
      queryFn: ({ signal }) => profileApi.getMe(signal),
      staleTime: 5 * 60 * 1000,
    }),
}

/** Tasdiqlash holati: botdan qaytgach yangilanishi uchun fokusda qayta so'raladi */
export function useVerificationQuery(enabled: boolean) {
  return useQuery({
    queryKey: profileKeys.verification(),
    queryFn: ({ signal }) => profileApi.verification(signal),
    enabled,
    staleTime: 15_000,
    refetchOnWindowFocus: true,
  })
}

/** Yuklash/o'chirish/yuborish: javob — yangi holat, keshga yoziladi; rasmlar qayta yuklanadi */
export function useVerificationActions() {
  const qc = useQueryClient()
  const apply = (state: VerificationState) => {
    qc.setQueryData(profileKeys.verification(), state)
    void qc.invalidateQueries({ queryKey: [...profileKeys.verification(), 'photo'] })
  }
  return {
    upload: useMutation({ mutationFn: profileApi.uploadVerificationPhoto, onSuccess: apply }),
    remove: useMutation({ mutationFn: profileApi.removeVerificationPhoto, onSuccess: apply }),
    submit: useMutation({ mutationFn: profileApi.submitVerification, onSuccess: apply }),
  }
}

export function useVerificationPhoto(n: number, version: number) {
  return useQuery({
    queryKey: [...profileKeys.verification(), 'photo', n, version],
    queryFn: ({ signal }) => profileApi.verificationPhoto(n, signal),
    staleTime: Infinity,
  })
}

export function useMeQuery() {
  return useQuery(profileQueries.me())
}

export function useUpdateMeMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (dto: UpdateProfileDto) => profileApi.updateMe(dto),
    onSuccess: (profile) => {
      const before = queryClient.getQueryData<Profile>(profileKeys.me())
      queryClient.setQueryData(profileKeys.me(), profile)
      // Rol almashsa "E'lonlarim" va qidiruv boshqa e'lonlarni ko'rsatadi — keshni yangilaymiz
      if (before && before.role !== profile.role) void queryClient.invalidateQueries({ queryKey: ['listings'] })
    },
  })
}

export const useMyPhotos = () => useQuery({ queryKey: profileKeys.photos(), queryFn: ({ signal }) => profileApi.photos(signal), staleTime: 60_000 })

/** Rasm qo'shish/o'chirish: profil (avatar_url) va e'lonlar ham yangilanadi */
export function usePhotoActions() {
  const qc = useQueryClient()
  const refresh = () => {
    void qc.invalidateQueries({ queryKey: profileKeys.photos() })
    void qc.invalidateQueries({ queryKey: profileKeys.me() })
    void qc.invalidateQueries({ queryKey: ['listings'] })
    void qc.invalidateQueries({ queryKey: ['public-profile'] })
  }
  return {
    upload: useMutation({ mutationFn: profileApi.uploadPhoto, onSuccess: refresh }),
    remove: useMutation({ mutationFn: profileApi.deletePhoto, onSuccess: refresh }),
  }
}

export const usePublicProfile = (id: string) =>
  useQuery({ queryKey: ['public-profile', id], queryFn: ({ signal }) => profileApi.publicProfile(id, signal), staleTime: 60_000, enabled: Boolean(id) })
