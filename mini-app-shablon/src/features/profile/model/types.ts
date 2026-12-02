import type { AmenityCode } from '@/shared/config'

export type Role = 'driver' | 'passenger'
/** Jinsi (ixtiyoriy) */
export type Gender = '' | 'male' | 'female'

export interface Profile {
  id: string
  telegram_id: number
  first_name: string
  last_name: string
  username: string
  role: Role | ''
  gender: Gender
  phone: string
  car_model: string
  /** Mashina kodi: marka yoki model ('chevrolet_cobalt'); '' — ko'rsatilmagan */
  car_brand: string
  /** Haydovchi mashinasidagi qulayliklar */
  amenities: AmenityCode[]
  /** Rol va telefon kiritilgan — e'lon bera oladi */
  onboarded: boolean
  /** Admin bloklagan — e'lon bera olmaydi */
  blocked: boolean
  /** Bloklash sababi (admin yozadi) */
  blocked_reason: string
  /** ADMIN_TELEGRAM_IDS ro'yxatida */
  is_admin: boolean
  /** Admin hujjatlarini tekshirgan haydovchi */
  verified: boolean
  /** taksi litsenziyasi (admin tasdiqlashda belgilagan) */
  licensed: boolean
  /** Profil rasmi ('' — yo'q) */
  avatar_url: string
}

/** Ochiq sahifa: telefon va Telegram id yo'q */
export interface PublicProfile {
  id: string
  first_name: string
  role: Role | ''
  gender: Gender
  verified: boolean
  licensed: boolean
  avatar_url: string
  car_brand: string
  car_model: string
  car_photos: string[]
  rating: number
  rating_count: number
  trips: number
  tags: { tag: string; total: number; complaint: boolean }[]
  member_since: string
}

export interface Photo {
  id: string
  kind: 'avatar' | 'car'
  url: string
  created_at: string
}

export type VerificationStatus = '' | 'draft' | 'pending' | 'approved' | 'rejected'

/** Haydovchini tasdiqlash holati (GET /me/verification) */
export interface VerificationState {
  verified: boolean
  status: VerificationStatus
  reject_reason: string
  photos: number
  /** t.me/<bot>?start=verify — hujjat yuborish botda (zaxira yo'l) */
  bot_link: string
  min_photos: number
  max_photos: number
}

export interface UpdateProfileDto {
  /** Ilovada tahrirlangan ism; bo'lmasa o'zgarmaydi */
  name?: string
  role: Role
  gender?: Gender
  phone: string
  car_model?: string
  car_brand?: string
  amenities?: AmenityCode[]
}
