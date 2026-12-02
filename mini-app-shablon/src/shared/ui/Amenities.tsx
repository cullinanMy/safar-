import { useTranslation } from 'react-i18next'
import {
  Armchair,
  BatteryCharging,
  CigaretteOff,
  Fuel,
  Luggage,
  type LucideIcon,
  Package,
  PawPrint,
  Snowflake,
} from 'lucide-react'
import { AMENITIES, type AmenityCode } from '@/shared/config'
import { cn } from '@/shared/utils'
import { Chip, ChipRow } from './Chip'
import s from './Amenities.module.css'

export const AMENITY_ICONS: Record<AmenityCode, LucideIcon> = {
  air_conditioner: Snowflake,
  big_trunk: Luggage,
  petrol: Fuel,
  charger: BatteryCharging,
  non_smoking: CigaretteOff,
  front_seat: Armchair,
  parcels: Package,
  pets: PawPrint,
}

interface PickerProps {
  /** grid — formalarda 2 ustun; scroll — qidiruvda bitta gorizontal qator */
  layout?: 'grid' | 'scroll'
  value: AmenityCode[]
  onChange: (value: AmenityCode[]) => void
  onToggle?: () => void
}

/** Qulayliklarni belgilash: haydovchi — mashinada borlari, yo'lovchi — keraklari. */
export function AmenityPicker({ value, onChange, onToggle, layout = 'grid' }: PickerProps) {
  const { t } = useTranslation()
  const toggle = (code: AmenityCode) => {
    onToggle?.()
    onChange(value.includes(code) ? value.filter((c) => c !== code) : AMENITIES.filter((c) => c === code || value.includes(c)))
  }
  const chips = AMENITIES.map((code) => {
    const Icon = AMENITY_ICONS[code]
    return (
      <Chip key={code} active={value.includes(code)} onClick={() => toggle(code)} className={layout === 'grid' ? s.gridChip : undefined}>
        <Icon size={18} strokeWidth={1.75} />
        <span className={s.chipLabel}>{t(`amenities.${code}`)}</span>
      </Chip>
    )
  })
  return layout === 'grid' ? <div className={s.grid}>{chips}</div> : <ChipRow>{chips}</ChipRow>
}

/** Faqat ko'rsatish: ikonka + nom (yoki `compact` — faqat ikonkalar). */
export function AmenityList({ codes, compact = false }: { codes: string[]; compact?: boolean }) {
  const { t } = useTranslation()
  const known = AMENITIES.filter((c) => codes.includes(c))
  if (known.length === 0) return null
  return (
    <div className={cn(s.list, compact && s.compact)}>
      {known.map((code) => {
        const Icon = AMENITY_ICONS[code]
        return (
          <span key={code} className={s.item} title={t(`amenities.${code}`)}>
            <Icon size={compact ? 16 : 18} strokeWidth={1.75} />
            {!compact && t(`amenities.${code}`)}
          </span>
        )
      })}
    </div>
  )
}
