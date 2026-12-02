import { useTranslation } from 'react-i18next'
import { ArrowUpDown, SquareArrowDownRight, SquareArrowUpRight } from 'lucide-react'
import { useHaptic } from '@/shared/hooks'
import { districtLabel, districtsOf } from '../model/districts'
import type { RegionCode } from '../model/types'
import { RegionSelect } from './RegionSelect'
import { cn } from '@/shared/utils'
import s from './RouteFields.module.css'

export interface Place {
  region: RegionCode | ''
  /** Tuman/shahar kodi; '' — butun viloyat */
  district?: string
  place?: string
}

interface Props {
  from: Place
  to: Place
  onFrom: (value: Place) => void
  onTo: (value: Place) => void
  /** Qidiruv: "Istalgan joy" mumkin; forma: aniq joy maydoni ham ko'rinadi */
  mode: 'search' | 'form'
  onSwap?: () => void
  error?: string
  /** Formada xato bo'lganda shu joyga scroll qilish uchun */
  id?: string
}

/** "Qayerdan" / "Qayerga": viloyat, keyin ixtiyoriy tuman/shahar; o'rtada almashtirish tugmasi. */
export function RouteFields({ from, to, onFrom, onTo, mode, onSwap, error, id }: Props) {
  const { t, i18n } = useTranslation()
  const haptic = useHaptic()
  const isForm = mode === 'form'
  const empty = isForm ? t('newListing.selectRegion') : t('listings.anyRegion')

  const row = (kind: 'from' | 'to', value: Place, onChange: (v: Place) => void) => {
    const Icon = kind === 'from' ? SquareArrowUpRight : SquareArrowDownRight
    const label = kind === 'from' ? t('listings.from') : t('listings.to')
    const districts = districtsOf(value.region)
    return (
      <div className={cn(s.card, Boolean(error) && s.cardError)}>
        <div className={s.row}>
          <Icon size={26} strokeWidth={1.6} className={s.icon} />
          <div className={s.body}>
            {value.region && <span className={s.caption}>{label}</span>}
            <RegionSelect
              value={value.region}
              // viloyat almashsa tuman tozalanadi
              onChange={(region) => onChange({ ...value, region, district: '' })}
              placeholder={value.region ? empty : label}
              allowEmpty={!isForm}
              aria-label={label}
            />
          </div>
        </div>
        {districts.length > 0 && (
          <select
            className={s.district}
            data-empty={!value.district || undefined}
            value={value.district ?? ''}
            aria-label={t('listings.district')}
            onChange={(e) => {
              haptic.selection()
              onChange({ ...value, district: e.target.value })
            }}
          >
            <option value="">
              {t('listings.district')} ({t('common.optional').toLowerCase()})
            </option>
            {districts.map((d) => (
              <option key={d.code} value={d.code}>
                {districtLabel(d, i18n.language)}
              </option>
            ))}
          </select>
        )}
        {isForm && value.region && (
          <input
            className={s.place}
            maxLength={80}
            placeholder={t('newListing.placePlaceholder')}
            value={value.place ?? ''}
            onChange={(e) => onChange({ ...value, place: e.target.value })}
          />
        )}
      </div>
    )
  }

  return (
    <div className={s.route} id={id}>
      {row('from', from, onFrom)}
      {row('to', to, onTo)}
      {onSwap && (
        <button
          type="button"
          className={s.swap}
          aria-label={t('listings.swap')}
          onClick={() => {
            haptic.impact('light')
            onSwap()
          }}
        >
          <ArrowUpDown size={20} />
        </button>
      )}
      {error && <p className={s.error}>{error}</p>}
    </div>
  )
}
