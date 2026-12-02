import type { RegionCode } from './types'

export interface Point {
  lat: number
  lng: number
}

/** Viloyat markazlari: xarita shu yerdan ochiladi. */
export const REGION_CENTERS: Record<RegionCode, [number, number]> = {
  toshkent_sh: [41.3111, 69.2797],
  toshkent_v: [41.0, 69.6],
  andijon: [40.7821, 72.3442],
  buxoro: [39.7747, 64.4286],
  fargona: [40.3864, 71.7864],
  jizzax: [40.1158, 67.8422],
  xorazm: [41.55, 60.6333],
  namangan: [41.0011, 71.6683],
  navoiy: [40.0844, 65.3792],
  qashqadaryo: [38.861, 65.7847],
  qoraqalpogiston: [42.46, 59.61],
  samarqand: [39.6542, 66.9597],
  sirdaryo: [40.4897, 68.7842],
  surxondaryo: [37.2242, 67.2783],
}

/** O'zbekiston chegarasi (backend bilan bir xil). */
export function inUzbekistan(p: Point) {
  return p.lat >= 37 && p.lat <= 46 && p.lng >= 55.5 && p.lng <= 73.5
}

/** Xaritada ochish havolalari */
export const mapLinks = (p: Point) => ({
  yandex: `https://yandex.uz/maps/?pt=${p.lng},${p.lat}&z=16&l=map`,
  google: `https://www.google.com/maps/search/?api=1&query=${p.lat},${p.lng}`,
})

/**
 * Koordinatadan qisqa manzil (OpenStreetMap Nominatim). Xato bo'lsa ''.
 * Masalan: "Yunusobod tumani, Amir Temur ko'chasi".
 */
export async function reverseGeocode(p: Point, lang = 'uz'): Promise<string> {
  try {
    const url = `https://nominatim.openstreetmap.org/reverse?format=jsonv2&lat=${p.lat}&lon=${p.lng}&zoom=17&accept-language=${lang}`
    const res = await fetch(url, { headers: { Accept: 'application/json' } })
    if (!res.ok) return ''
    const data = (await res.json()) as { address?: Record<string, string> }
    const a = data.address ?? {}
    const district = a.city_district || a.suburb || a.county || a.town || a.village || ''
    const street = [a.road, a.house_number].filter(Boolean).join(' ')
    const place = a.amenity || a.shop || a.building || ''
    return [district, street || place].filter(Boolean).join(', ').slice(0, 160)
  } catch {
    return ''
  }
}

/** Yandex Navigator: haydovchi uchun yo'l ko'rsatish (ilova bo'lmasa brauzerda ochiladi) */
export const navigatorLink = (p: Point) => `https://yandex.uz/maps/?rtext=~${p.lat},${p.lng}&rtt=auto`
