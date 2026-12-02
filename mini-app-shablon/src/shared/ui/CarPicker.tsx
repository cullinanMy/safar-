import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { CAR_MAKES, carMakeOf } from '@/shared/config'
import { useHaptic } from '@/shared/hooks'
import { Chip, ChipRow } from './Chip'
import s from './ui.module.css'

type Make = (typeof CAR_MAKES)[number]

const makeLabel = (mk: Make, other: string) => (mk.code === 'other' ? other : mk.label)

interface SingleProps {
  /** Haydovchi: bitta mashina (model yoki marka kodi), '' — tanlanmagan */
  value: string
  onChange: (code: string) => void
}

/** Haydovchi mashinasi: avval marka, keyin model. */
export function CarSelect({ value, onChange }: SingleProps) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const make = CAR_MAKES.find((mk) => mk.code === carMakeOf(value))
  const models = make ? Object.entries(make.models as Record<string, string>) : []

  return (
    <div className={s.carPicker}>
      <ChipRow wrap>
        {CAR_MAKES.map((mk) => (
          <Chip
            key={mk.code}
            active={make?.code === mk.code}
            onClick={() => {
              haptic.selection()
              onChange(make?.code === mk.code ? '' : mk.code)
            }}
          >
            {makeLabel(mk, t('carBrands.other'))}
          </Chip>
        ))}
      </ChipRow>
      {models.length > 0 && (
        <>
          <span className={s.carPickerLabel}>{t('cars.model')}</span>
          <ChipRow wrap>
            {models.map(([code, name]) => (
              <Chip
                key={code}
                active={value === code}
                onClick={() => {
                  haptic.selection()
                  onChange(value === code ? make!.code : code)
                }}
              >
                {name}
              </Chip>
            ))}
          </ChipRow>
        </>
      )}
    </div>
  )
}

interface MultiProps {
  /** Yo'lovchi: mos mashinalar; [] — istalgan */
  value: string[]
  onChange: (codes: string[]) => void
}

/**
 * Yo'lovchi uchun: qaysi mashinalar mos. Marka belgilansa — istalgan modeli,
 * ochilgan markada aniq modellarni ham tanlash mumkin.
 */
export function CarWishPicker({ value, onChange }: MultiProps) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const [open, setOpen] = useState<string>(() => (value[0] ? carMakeOf(value[0]) : ''))
  const ofMake = (code: string) => value.filter((v) => carMakeOf(v) === code)
  const openMake = CAR_MAKES.find((mk) => mk.code === open)
  const models = openMake ? Object.entries(openMake.models as Record<string, string>) : []

  const toggleMake = (code: string) => {
    haptic.selection()
    if (ofMake(code).length > 0) {
      onChange(value.filter((v) => carMakeOf(v) !== code))
      if (open === code) setOpen('')
    } else {
      onChange([...value, code])
      setOpen(code)
    }
  }

  const toggleModel = (makeCode: string, code: string) => {
    haptic.selection()
    const rest = value.filter((v) => carMakeOf(v) !== makeCode)
    const current = ofMake(makeCode).filter((v) => v !== makeCode)
    const next = current.includes(code) ? current.filter((v) => v !== code) : [...current, code]
    // aniq model qolmasa — markaning istalgan modeli
    onChange([...rest, ...(next.length ? next : [makeCode])])
  }

  return (
    <div className={s.carPicker}>
      <ChipRow wrap>
        <Chip
          active={value.length === 0}
          onClick={() => {
            haptic.selection()
            onChange([])
            setOpen('')
          }}
        >
          {t('cars.any')}
        </Chip>
        {CAR_MAKES.filter((mk) => mk.code !== 'other').map((mk) => {
          const n = ofMake(mk.code).filter((v) => v !== mk.code).length
          return (
            <Chip key={mk.code} active={ofMake(mk.code).length > 0} onClick={() => toggleMake(mk.code)}>
              {mk.label}
              {n > 0 && ` · ${n}`}
            </Chip>
          )
        })}
      </ChipRow>
      {openMake && models.length > 0 && ofMake(openMake.code).length > 0 && (
        <>
          <span className={s.carPickerLabel}>{t('cars.modelsOf', { make: openMake.label })}</span>
          <ChipRow wrap>
            <Chip
              active={value.includes(openMake.code)}
              onClick={() => {
                haptic.selection()
                onChange([...value.filter((v) => carMakeOf(v) !== openMake.code), openMake.code])
              }}
            >
              {t('cars.anyModel')}
            </Chip>
            {models.map(([code, name]) => (
              <Chip key={code} active={value.includes(code)} onClick={() => toggleModel(openMake.code, code)}>
                {name}
              </Chip>
            ))}
          </ChipRow>
        </>
      )}
      {value.length > 0 && !openMake && (
        <ChipRow wrap>
          {[...new Set(value.map(carMakeOf))].map((code) => (
            <button key={code} type="button" className={s.carPickerMore} onClick={() => setOpen(code)}>
              {t('cars.chooseModels', { make: CAR_MAKES.find((mk) => mk.code === code)?.label ?? code })}
            </button>
          ))}
        </ChipRow>
      )}
    </div>
  )
}
