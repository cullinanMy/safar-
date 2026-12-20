import type { RouteObject } from 'react-router-dom'
import { paths } from '@/shared/config'

export const listingsRoutes: RouteObject[] = [
  {
    path: paths.search,
    lazy: async () => ({ Component: (await import('./pages/SearchPage')).default }),
  },
  {
    path: paths.listingDetail,
    lazy: async () => ({ Component: (await import('./pages/ListingDetailPage')).default }),
  },
  {
    path: paths.listingAudience,
    lazy: async () => ({ Component: (await import('./pages/ListingAudiencePage')).default }),
  },
  {
    path: paths.listingNew,
    lazy: async () => ({ Component: (await import('./pages/CreateListingPage')).default }),
  },
  {
    path: paths.myListings,
    lazy: async () => ({ Component: (await import('./pages/MyListingsPage')).default }),
  },
]
