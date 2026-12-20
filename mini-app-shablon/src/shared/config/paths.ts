/** Hamma route yo'llari bitta joyda. Linklarda string yozma — shuni ishlat. */
export const paths = {
  home: '/',
  search: '/search',
  settings: '/settings',
  listingNew: '/new',
  listingDetail: '/listings/:id',
  listingAudience: '/listings/:id/audience',
  myListings: '/my',
  profile: '/profile',
  onboarding: '/onboarding',
  admin: '/admin',
  adminUser: '/admin/users/:id',
  adminListingAudience: '/admin/listings/:id/audience',
  help: '/help',
  notifications: '/notifications',
  user: '/u/:id',
  // @gen:paths
} as const

/** Parametrli yo'llar uchun yordamchilar. */
export const toListing = (id: string) => `/listings/${id}`
export const toListingAudience = (id: string) => `/listings/${id}/audience`
export const toUser = (id: string) => `/u/${id}`
export const toAdminUser = (id: string) => `/admin/users/${id}`
export const toAdminListingAudience = (id: string) => `/admin/listings/${id}/audience`
