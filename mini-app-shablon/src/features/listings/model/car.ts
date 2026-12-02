import { carName } from '@/shared/config'
import type { ListingOwner } from './types'

/** "Chevrolet Cobalt · oq" — mashina nomi + haydovchi yozgan rang/izoh. */
export function carLabel(owner: Pick<ListingOwner, 'car_brand' | 'car_model'>) {
  return [carName(owner.car_brand), owner.car_model].filter(Boolean).join(' · ')
}
