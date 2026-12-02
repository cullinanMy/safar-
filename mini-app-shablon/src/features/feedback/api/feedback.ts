import { useMutation } from '@tanstack/react-query'
import { api } from '@/shared/api'

export interface FeedbackDto {
  rating: number
  comment?: string
  /** "Topdim" bilan yopilgan e'lon */
  listing_id?: string
}

export const feedbackApi = {
  send: async (dto: FeedbackDto) => {
    const { data } = await api.post<{ id: string }>('/feedback', dto)
    return data
  },
}

export function useSendFeedback() {
  return useMutation({ mutationFn: feedbackApi.send })
}
