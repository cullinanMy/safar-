import { QueryClient } from '@tanstack/react-query'
import { ApiError } from './errors'

/**
 * Ortiqcha so'rovlarni kamaytiruvchi default'lar.
 * Kerak bo'lsa alohida query'da override qil (staleTime, refetchInterval ...).
 */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // 1 daqiqa ichida qayta mount bo'lsa so'rov ketmaydi, cache'dan oladi
      staleTime: 60 * 1000,
      // Ishlatilmagan cache 5 daqiqa saqlanadi
      gcTime: 5 * 60 * 1000,
      // Mini app tez-tez fokus yo'qotadi — har safar refetch shart emas
      refetchOnWindowFocus: false,
      refetchOnReconnect: true,
      // 4xx xatolarda qayta urinish befoyda
      retry: (failureCount, error) => {
        if (error instanceof ApiError && error.isClientError) return false
        return failureCount < 2
      },
    },
    mutations: {
      retry: false,
    },
  },
})
