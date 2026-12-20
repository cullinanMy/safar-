import type { RouteObject } from 'react-router-dom'
import { paths } from '@/shared/config'

export const adminRoutes: RouteObject[] = [
  {
    path: paths.admin,
    lazy: async () => ({ Component: (await import('./pages/AdminPage')).default }),
  },
  {
    path: paths.adminListingAudience,
    lazy: async () => ({ Component: (await import('./pages/AdminListingAudiencePage')).default }),
  },
  {
    path: paths.adminUser,
    lazy: async () => ({ Component: (await import('./pages/AdminUserPage')).default }),
  },
]
