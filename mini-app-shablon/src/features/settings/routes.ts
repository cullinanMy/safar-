import type { RouteObject } from 'react-router-dom'
import { paths } from '@/shared/config'

export const settingsRoutes: RouteObject[] = [
  {
    path: paths.settings,
    lazy: async () => ({ Component: (await import('./pages/SettingsPage')).default }),
  },
]
