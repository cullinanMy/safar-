import type { CloseReason, Listing } from '@/features/listings'
import type { Profile } from '@/features/profile'

export interface AdminStats {
  users_total: number
  drivers: number
  passengers: number
  users_new_today: number
  users_blocked: number
  listings_total: number
  listings_new_today: number
  offers_active: number
  requests_active: number
  found_via_safar: number
  feedback_total: number
  rating_avg: number
  reports_open: number
  verifications_pending: number
  top_routes: { from_region: string; to_region: string; total: number }[]
}

export interface AdminUser extends Profile {
  blocked_at?: string
  created_at: string
  listings_count: number
  language_code: string
}

export interface AdminListing extends Listing {
  owner_id: string
  owner_telegram_id: number
  owner_blocked: boolean
}

export interface Paged<T> {
  items: T[]
  total: number
}

export type Audience = 'all' | 'driver' | 'passenger'

export interface BroadcastStatus {
  audience: string
  media_kind?: 'photo' | 'video' | 'document'
  total: number
  sent: number
  failed: number
  running: boolean
  started_at?: string
  ended_at?: string
}

export interface SupportSettings {
  enabled: boolean
  card_number: string
  network: string
  holder: string
  bank: string
  note: string
}

export interface UserFilter {
  role: '' | 'driver' | 'passenger'
  search: string
  /** faqat bloklanganlar */
  blocked?: boolean
}

export interface ListingFilter {
  kind: '' | 'offer' | 'request'
  /** closed:<sabab> — yopilish sababi böyiça (found_safar, found_other, cancelled, expired, admin) */
  status: '' | 'active' | 'closed' | `closed:${CloseReason}`
  search: string
  /** YYYY-MM-DD (Toshkent): shu kuni jo'naydigan e'lonlar, o'tgan kunlar ham */
  day?: string
}

export const PAGE_SIZE = 20

export interface AdminFeedback {
  id: string
  rating: number
  comment: string
  listing_id?: string
  created_at: string
  author_name: string
  author_username: string
  author_telegram_id: number
  author_role: string
}

export interface AdminVerification {
  id: string
  profile_id: string
  status: 'pending' | 'approved' | 'rejected'
  photos: number
  reject_reason: string
  created_at: string
  submitted_at?: string
  reviewed_at?: string
  first_name: string
  last_name: string
  username: string
  telegram_id: number
  phone: string
  car_brand: string
  car_model: string
  verified: boolean
  licensed: boolean
}

export interface AdminReport {
  id: string
  reason: 'fake' | 'wrong_phone' | 'rude' | 'no_show' | 'other'
  comment: string
  status: 'open' | 'resolved'
  listing_id?: string
  created_at: string
  resolved_at?: string
  reporter_name: string
  reporter_telegram_id: number
  target_id: string
  target_name: string
  target_username: string
  target_telegram_id: number
  target_phone: string
  target_role: string
  target_blocked: boolean
  target_reports: number
}

export interface SearchMiss {
  kind: 'offer' | 'request'
  from_region: string
  to_region: string
  searches: number
  people: number
  upcoming: number
  last_at: string
}

/** "Kim eng ko'p odam olib keldi" — do'st havolalari */
export interface AdminInviter {
  profile_id: string
  first_name: string
  last_name: string
  username: string
  role: '' | 'driver' | 'passenger'
  invited: number
}

/** "Kelmadi" belgisi ko'p tushganlar */
export interface AdminNoShow {
  profile_id: string
  first_name: string
  last_name: string
  username: string
  role: '' | 'driver' | 'passenger'
  total: number
}

/** E'lon "Ulashish" statistikasi */
export interface AdminShares {
  total: number
  recent: number
  sharers: number
  top: { listing_id: string; kind: 'offer' | 'request'; from_region: string; to_region: string; owner_name: string; owner_username: string; shares: number }[]
}

/** "Hozir bo'shman" statistikasi */
export interface AdminFreeDrivers {
  free_now: number
  marks_recent: number
  drivers_recent: number
  marks_total: number
  by_region: { region: string; total: number }[]
}

/** Admin panel "Xabarlar": botga yozgan odam (bitta suhbat) */
export interface InboxThread {
  telegram_id: number
  profile_id: string
  first_name: string
  last_name: string
  username: string
  phone: string
  role: '' | 'driver' | 'passenger'
  blocked: boolean
  last_text: string
  last_direction: 'in' | 'out'
  last_at: string
  unread: number
}

export interface InboxMessage {
  id: number
  direction: 'in' | 'out'
  text: string
  read: boolean
  created_at: string
}

/** Admin: bitta foydalanuvchi sahifasi (GET /admin/users/{id}) */
export interface PersonRef {
  id: string
  first_name: string
  username: string
  telegram_id: number
  role: '' | 'driver' | 'passenger'
}

export interface AdminUserStats {
  listings_total: number
  listings_active: number
  found_via_safar: number
  contacts_received: number
  contacts_made: number
  rating: number
  rating_count: number
  ratings_given: number
  no_shows: number
  reports_against: number
  reports_by: number
  invited: number
  shares: number
  messages: number
}

export interface AdminUserRating {
  id: string
  stars: number
  tags: string[]
  comment: string
  created_at: string
  from: PersonRef
  from_region: string
  to_region: string
  departs_at?: string
}

export interface AdminUserListing {
  id: string
  kind: 'offer' | 'request'
  from_region: string
  to_region: string
  from_district: string
  to_district: string
  departs_at: string
  seats: number
  price: number
  status: 'active' | 'closed'
  close_reason: string
  created_at: string
}

export interface AdminUserReport {
  id: string
  reason: 'fake' | 'wrong_phone' | 'rude' | 'no_show' | 'other'
  comment: string
  status: 'open' | 'resolved'
  created_at: string
  reporter: PersonRef
}

export interface AdminUserDetail {
  user: AdminUser
  stats: AdminUserStats
  inviter?: PersonRef
  ratings: AdminUserRating[]
  listings: AdminUserListing[]
  reports: AdminUserReport[]
}

/** Eʼlonni oçgan yoki qoʻngʻiroq/yoziş tugmasini bosgan odam */
export interface AudiencePerson {
  profile_id: string
  first_name: string
  last_name: string
  username: string
  telegram_id: number
  /** Oxirgi körgan vaqti / tugmani bosgan vaqti */
  at: string
  /** Necha marta oçgan (bogʻlanganlarda doim 1) */
  count: number
}

export interface ListingAudience {
  viewers: AudiencePerson[]
  contacts: AudiencePerson[]
  viewers_total: number
  /** Jami oçilişlar (bir odam bir necha marta oçişi mumkin) */
  opens: number
  contacts_total: number
}
