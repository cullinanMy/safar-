import type { RouteObject } from 'react-router-dom'
import { paths } from '@/shared/config'

export const homeRoutes: RouteObject[] = [
  {
    path: paths.home,
    lazy: async () => ({ Component: (await import('./pages/HomePage')).default }),
  },
  {
    path: paths.help,
    lazy: async () => ({ Component: (await import('./pages/HelpPage')).default }),
  },
]
