import type { AmenityCode, RegionCode } from '@/shared/config'

export type { RegionCode }

/** offer — haydovchi bo'sh joy taklif qiladi, request — yo'lovchi haydovchi qidiradi */
export type ListingKind = 'offer' | 'request'
export type ListingStatus = 'active' | 'closed'

export interface ListingOwner {
  /** Profil id — ochiq sahifa (/u/:id) */
  id: string
  /** Profil rasmi ('' — yo'q) */
  avatar_url: string
  first_name: string
  username: string
  car_model: string
  car_brand: string
  /** '' — ko'rsatilmagan */
  gender: '' | 'male' | 'female'
  /** Safarlardan keyingi baho (0 — hali yo'q) */
  rating: number
  rating_count: number
  /** Admin hujjatlarini tekshirgan haydovchi */
  verified: boolean
  licensed: boolean
}

/** E'lon egasi safar atrofida kim bilan bog'langan */
export interface Counterpart {
  profile_id: string
  first_name: string
  car_brand: string
  car_model: string
  role: '' | 'driver' | 'passenger'
}

export type ReportReason = 'fake' | 'wrong_phone' | 'rude' | 'no_show' | 'other'

export interface Listing {
  id: string
  kind: ListingKind
  from_region: RegionCode
  from_place: string
  to_region: RegionCode
  to_place: string
  /** Tuman/shahar kodi; '' — butun viloyat */
  from_district: string
  to_district: string
  /** ISO 8601 (UTC) */
  departs_at: string
  seats: number
  /** so'm, 1 joy uchun; 0 — kelishiladi */
  price: number
  comment: string
  phone: string
  status: ListingStatus
  /** offer — mashinada bor, request — yo'lovchiga kerak */
  amenities: AmenityCode[]
  /** request: yo'lovchi o'zi emas, pochta jo'natadi */
  parcel: boolean
  /** request: mos mashinalar (marka yoki model kodi); bo'sh — istalgan */
  car_brands: string[]
  /** request: olib ketish nuqtasi */
  pickup: { lat: number; lng: number; address: string } | null
  close_reason: CloseReason | ''
  is_mine: boolean
  created_at: string
  owner: ListingOwner
}

/** "Topdim": Safar orqali / boshqa joydan topdim, rejam o'zgardi; admin — admin yopgan */
export type CloseReason = 'found_safar' | 'found_other' | 'cancelled' | 'admin' | 'expired'

export interface ListingSearchParams {
  kind: ListingKind
  from?: RegionCode
  to?: RegionCode
  from_district?: string
  to_district?: string
  /** YYYY-MM-DD, Toshkent vaqti */
  date?: string
  /** vergul bilan: e'londa hammasi bo'lishi kerak */
  amenities?: string
  /** offer: vergul bilan mashina kodlari */
  cars?: string
  /** request: 'true' — faqat pochta, 'false' — faqat yo'lovchilar */
  parcel?: 'true' | 'false'
  /** Toshkent vaqti, HH:MM: shu vaqtdan / shu vaqtgacha */
  time_from?: string
  time_to?: string
  /** E'lon egasining jinsi */
  gender?: 'male' | 'female'
  /** Faqat admin tasdiqlagan haydovchilar */
  verified?: 'true'
}

export interface ListingPage {
  items: Listing[]
  total: number
  page: number
  limit: number
}

export interface CreateListingDto {
  kind: ListingKind
  from_region: RegionCode
  from_place?: string
  to_region: RegionCode
  to_place?: string
  from_district?: string
  to_district?: string
  departs_at: string
  seats: number
  price?: number
  comment?: string
  amenities?: AmenityCode[]
  parcel?: boolean
  car_brands?: string[]
  pickup_lat?: number
  pickup_lng?: number
  pickup_address?: string
}

/** Haydovchi qidiruvi: '' — hammasi, people — yo'lovchilar, parcel — pochta */
export type RequestFilter = '' | 'people' | 'parcel'

/** Kun vaqti: '' — istalgan */
export type TimeSlot = '' | 'morning' | 'day' | 'evening' | 'night'

export const TIME_SLOTS: Record<Exclude<TimeSlot, ''>, { from?: string; to?: string; emoji: string }> = {
  morning: { from: '05:00', to: '12:00', emoji: '🌅' },
  day: { from: '12:00', to: '17:00', emoji: '☀️' },
  evening: { from: '17:00', emoji: '🌆' },
  night: { to: '05:00', emoji: '🌙' },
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
