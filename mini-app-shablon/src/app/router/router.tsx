import { createBrowserRouter } from 'react-router-dom'
import { homeRoutes } from '@/features/home'
import { settingsRoutes } from '@/features/settings'
import { listingsRoutes } from '@/features/listings'
import { profileRoutes } from '@/features/profile'
import { adminRoutes } from '@/features/admin'
import { notificationsRoutes } from '@/features/notifications'
// @gen:imports
import { PageLoader } from '@/shared/ui'
import { RootLayout } from '../layouts/RootLayout'
import { RouteError } from './RouteError'

/**
 * Har feature o'z route'larini index.ts orqali eksport qiladi,
 * bu yerda faqat yig'iladi. Yangi feature -> shu massivga qo'sh.
 *
 * BrowserRouter ishlatilgan: Telegram launch parametrlarni URL hash'ga (#tgWebAppData=...)
 * yozadi, HashRouter bilan to'qnashadi. Hosting'da SPA fallback (hamma yo'l -> index.html) kerak.
 */
export const router = createBrowserRouter([
  {
    element: <RootLayout />,
    errorElement: <RouteError />,
    // lazy route birinchi marta yuklanayotganda ko'rinadi
    hydrateFallbackElement: <PageLoader />,
    children: [
      ...homeRoutes,
      ...settingsRoutes,
      ...listingsRoutes,
      ...profileRoutes,
      ...adminRoutes,
      ...notificationsRoutes,
      // @gen:routes
    ],
  },
])
