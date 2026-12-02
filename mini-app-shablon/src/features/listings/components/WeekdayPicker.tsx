import { useTranslation } from 'react-i18next'
import { useHaptic } from '@/shared/hooks'
import { cn } from '@/shared/utils'
import { weekdayBit } from '../api/recurring'
import s from './WeekdayPicker.module.css'

/** Hafta kunlari (Du...Ya) — bit maska bilan. */
export function WeekdayPicker({ value, onChange }: { value: number; onChange: (mask: number) => void }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const names = t('calendar.weekdays').split(',')
  return (
    <div className={s.row} role="group">
      {names.map((name, i) => {
        const on = (value & weekdayBit(i)) !== 0
        return (
          <button
            key={name}
            type="button"
            aria-pressed={on}
            className={cn(s.day, on && s.on, i >= 5 && s.weekend)}
            onClick={() => {
              haptic.selection()
              onChange(value ^ weekdayBit(i))
            }}
          >
            {name}
          </button>
        )
      })}
    </div>
  )
}
