/**
 * Backend bilan bir xil kodlar (internal/entity/region.go, amenity.go).
 * Nomlar tarjimada: regions.*, amenities.*, carBrands.other; mashina nomlari — CAR_MAKES.
 */
export const REGIONS = [
  'toshkent_sh',
  'toshkent_v',
  'andijon',
  'buxoro',
  'fargona',
  'jizzax',
  'xorazm',
  'namangan',
  'navoiy',
  'qashqadaryo',
  'qoraqalpogiston',
  'samarqand',
  'sirdaryo',
  'surxondaryo',
] as const
export type RegionCode = (typeof REGIONS)[number]

export const AMENITIES = [
  'air_conditioner',
  'big_trunk',
  'petrol',
  'charger',
  'non_smoking',
  'front_seat',
  'parcels',
  'pets',
] as const
export type AmenityCode = (typeof AMENITIES)[number]

/**
 * Mashinalar: marka -> modellar (backend internal/entity/amenity.go bilan bir xil kodlar).
 * Model kodi "<marka>_<model>". Marka kodining özi — "modeli ko'rsatilmagan" (filtrda: istalgan modeli).
 * Nomlar tarjima qilinmaydi (faqat "other").
 */
export const CAR_MAKES = [
  {
    code: 'chevrolet',
    label: 'Chevrolet',
    models: {
      chevrolet_cobalt: 'Cobalt',
      chevrolet_gentra: 'Gentra',
      chevrolet_nexia: 'Nexia',
      chevrolet_lacetti: 'Lacetti',
      chevrolet_malibu: 'Malibu',
      chevrolet_onix: 'Onix',
      chevrolet_monza: 'Monza',
      chevrolet_tracker: 'Tracker',
      chevrolet_captiva: 'Captiva',
      chevrolet_equinox: 'Equinox',
      chevrolet_orlando: 'Orlando',
      chevrolet_spark: 'Spark',
      chevrolet_damas: 'Damas',
      chevrolet_tahoe: 'Tahoe',
    },
  },
  {
    code: 'byd',
    label: 'BYD',
    models: {
      byd_song_plus: 'Song Plus',
      byd_song_pro: 'Song Pro',
      byd_chazor: 'Chazor',
      byd_qin_plus: 'Qin Plus',
      byd_han: 'Han',
      byd_seagull: 'Seagull',
      byd_e2: 'E2',
      byd_yuan_up: 'Yuan Up',
      byd_tang: 'Tang',
    },
  },
  { code: 'kia', label: 'Kia', models: { kia_k5: 'K5', kia_sonet: 'Sonet', kia_seltos: 'Seltos', kia_sportage: 'Sportage', kia_carnival: 'Carnival' } },
  { code: 'hyundai', label: 'Hyundai', models: { hyundai_elantra: 'Elantra', hyundai_sonata: 'Sonata', hyundai_tucson: 'Tucson', hyundai_staria: 'Staria' } },
  { code: 'toyota', label: 'Toyota', models: { toyota_camry: 'Camry', toyota_corolla: 'Corolla', toyota_rav4: 'RAV4' } },
  { code: 'chery', label: 'Chery', models: { chery_tiggo_7: 'Tiggo 7', chery_tiggo_8: 'Tiggo 8', chery_arrizo_8: 'Arrizo 8' } },
  { code: 'haval', label: 'Haval', models: { haval_jolion: 'Jolion', haval_h6: 'H6', haval_dargo: 'Dargo' } },
  { code: 'lada', label: 'Lada', models: { lada_vesta: 'Vesta', lada_granta: 'Granta', lada_largus: 'Largus' } },
  { code: 'daewoo', label: 'Daewoo', models: { daewoo_nexia: 'Nexia', daewoo_matiz: 'Matiz' } },
  { code: 'other', label: '', models: {} },
] as const satisfies readonly { code: string; label: string; models: Record<string, string> }[]

export type CarMakeCode = (typeof CAR_MAKES)[number]['code']

/** Marka yoki model kodi ("chevrolet", "chevrolet_cobalt"). */
export type CarCode = string

const carLabels: Record<string, string> = Object.fromEntries(
  CAR_MAKES.flatMap((mk) => [[mk.code, mk.label], ...Object.entries(mk.models).map(([code, name]) => [code, `${mk.label} ${name}`])]),
)

/** "chevrolet_cobalt" -> "Chevrolet Cobalt"; "other" va noma'lum -> "" */
export function carName(code: string): string {
  return carLabels[code] ?? ''
}

/** "chevrolet_cobalt" -> "chevrolet" */
export function carMakeOf(code: string): string {
  const i = code.indexOf('_')
  return i === -1 ? code : code.slice(0, i)
}
