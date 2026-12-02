import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { AmenityCode } from '@/shared/config'
import type { ListingKind, RegionCode, RequestFilter, TimeSlot } from './types'

/** Qidiruv filtri — faqat UI holati. Keyingi kirishda ham eslab qoladi. */
interface SearchState {
  kind: ListingKind
  from: RegionCode | ''
  to: RegionCode | ''
  /** '' — butun viloyat */
  fromDistrict: string
  toDistrict: string
  /** YYYY-MM-DD; '' — istalgan kun */
  date: string
  /** Yo'lovchi uchun kerakli qulayliklar (faqat haydovchi e'lonlarini filtrlaydi) */
  amenities: AmenityCode[]
  /** Yo'lovchi qidirayotgan mashinalar (marka yoki model kodi) */
  cars: string[]
  /** Haydovchi: yo'lovchilar yoki pochta */
  requestFilter: RequestFilter
  /** Kun vaqti (ertalab, kunduzi...) */
  timeSlot: TimeSlot
  /** E'lon egasining jinsi: '' — hammasi */
  gender: '' | 'male' | 'female'
  /** Faqat tasdiqlangan haydovchilar */
  verifiedOnly: boolean
  setVerifiedOnly: (v: boolean) => void
  setTimeSlot: (slot: TimeSlot) => void
  setGender: (gender: '' | 'male' | 'female') => void
  setAmenities: (amenities: AmenityCode[]) => void
  setCars: (cars: string[]) => void
  setRequestFilter: (filter: RequestFilter) => void
  setKind: (kind: ListingKind) => void
  setFrom: (from: RegionCode | '', district?: string) => void
  setTo: (to: RegionCode | '', district?: string) => void
  swap: () => void
  setDate: (date: string) => void
}

export const useListingSearchStore = create<SearchState>()(
  persist(
    (set) => ({
      kind: 'offer',
      from: '',
      to: '',
      fromDistrict: '',
      toDistrict: '',
      date: '',
      amenities: [],
      cars: [],
      requestFilter: '',
      timeSlot: '',
      gender: '',
      verifiedOnly: false,
      setVerifiedOnly: (verifiedOnly) => set({ verifiedOnly }),
      setTimeSlot: (timeSlot) => set({ timeSlot }),
      setGender: (gender) => set({ gender }),
      setAmenities: (amenities) => set({ amenities }),
      setCars: (cars) => set({ cars }),
      setRequestFilter: (requestFilter) => set({ requestFilter }),
      setKind: (kind) => set({ kind }),
      // Viloyat o'zgarsa tuman ham tozalanadi
      setFrom: (from, district = '') => set({ from, fromDistrict: from ? district : '' }),
      setTo: (to, district = '') => set({ to, toDistrict: to ? district : '' }),
      swap: () => set((s) => ({ from: s.to, to: s.from, fromDistrict: s.toDistrict, toDistrict: s.fromDistrict })),
      setDate: (date) => set({ date }),
    }),
    {
      name: 'app-listings-search',
      version: 2,
      // Sanani saqlamaymiz: ertasi kuni eskirib qoladi
      partialize: (s) => ({
        kind: s.kind,
        from: s.from,
        to: s.to,
        fromDistrict: s.fromDistrict,
        toDistrict: s.toDistrict,
        amenities: s.amenities,
        cars: s.cars,
        requestFilter: s.requestFilter,
        gender: s.gender,
        verifiedOnly: s.verifiedOnly,
      }),
      // eski versiyada cars/requestFilter yo'q — boshlang'ich qiymatlar bilan birlashadi
      migrate: (persisted) => persisted as SearchState,
    },
  ),
)
