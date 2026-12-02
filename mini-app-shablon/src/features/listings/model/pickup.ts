import type { Point } from './geo'

export interface PickupValue {
  point: Point | null
  /** Xaritadan avtomatik aniqlangan manzil */
  address: string
  /** Foydalanuvchi yozgan mo'ljal */
  landmark: string
}

/** Haydovchiga ko'rinadigan yakuniy matn: "Yunusobod, Amir Temur 12 (Çorsu bozori oldi)" */
export function pickupText(v: PickupValue) {
  const landmark = v.landmark.trim()
  if (v.address && landmark) return `${v.address} (${landmark})`.slice(0, 160)
  return (v.address || landmark).slice(0, 160)
}
