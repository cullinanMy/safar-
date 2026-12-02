import type { RouteObject } from 'react-router-dom'
import { paths } from '@/shared/config'

export const notificationsRoutes: RouteObject[] = [
  {
    path: paths.notifications,
    lazy: async () => ({ Component: (await import('./pages/NotificationsPage')).default }),
  },
]
