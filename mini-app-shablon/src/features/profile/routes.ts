import type { RouteObject } from 'react-router-dom'
import { paths } from '@/shared/config'

export const profileRoutes: RouteObject[] = [
  {
    path: paths.profile,
    lazy: async () => ({ Component: (await import('./pages/ProfilePage')).default }),
  },
  {
    path: paths.user,
    lazy: async () => ({ Component: (await import('./pages/PublicProfilePage')).default }),
  },
  {
    path: paths.onboarding,
    lazy: async () => ({ Component: (await import('./pages/OnboardingPage')).default }),
  },
]
