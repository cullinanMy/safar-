import { DISTRICTS, type District, type RegionCode } from '@/shared/config'
import { latinToCyrillic } from '@/shared/i18n/translit'

const byCode = new Map<string, District>()
for (const list of Object.values(DISTRICTS)) for (const d of list) byCode.set(d.code, d)

/** Tuman nomi tilga qarab: ru — ruscha, uz-Cyrl — kirillga o'girilgan, qolgani — o'zbek lotin. */
export function districtLabel(d: District, language: string): string {
  if (language.startsWith('ru')) return d.ru
  if (language === 'uz-Cyrl') return latinToCyrillic(d.uz)
  return d.uz
}

/** Tuman/shahar nomi joriy tilda (en — o'zbekcha nomi). */
export function districtName(code: string, language: string): string {
  const d = byCode.get(code)
  return d ? districtLabel(d, language) : ''
}

export function districtsOf(region: RegionCode | ''): District[] {
  return region ? DISTRICTS[region] : []
}
