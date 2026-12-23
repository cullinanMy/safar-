import { useMutation, useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api'

/** Bot yuboradigan qöllanma videolari (fayl nomlari bilan bir xil) */
export type TutorialName = 'driver_login' | 'passenger_login' | 'finding_passenger' | 'finding_driver'

export const useTutorials = () =>
  useQuery({
    queryKey: ['tutorials'],
    queryFn: async ({ signal }) => (await api.get<{ enabled: boolean; items: TutorialName[] }>('/tutorials', { signal })).data,
    staleTime: 10 * 60_000,
  })

/** Bot shu videoni foydalanuvçining Telegram çatiga yuboradi */
export const useSendTutorial = () =>
  useMutation({
    mutationFn: async (name: TutorialName) => {
      await api.post(`/tutorials/${name}/send`)
    },
  })
