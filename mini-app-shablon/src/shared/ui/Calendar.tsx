import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useHaptic } from '@/shared/hooks'
import { cn, toDateInput } from '@/shared/utils'
import s from './Calendar.module.css'

interface CalendarProps {
  /** YYYY-MM-DD yoki '' */
  value: string
  onChange: (date: string) => void
  /** Eng erta kun (YYYY-MM-DD); odatda bugun */
  min?: string
  /** Eng kech kun (YYYY-MM-DD) */
  max?: string
}

const monthStart = (date: string) => new Date(`${date.slice(0, 7)}-01T12:00`)

/** Katta oylik kalendar: bir bosishda kun tanlanadi. */
export function Calendar({ value, onChange, min, max }: CalendarProps) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const [view, setView] = useState(() => monthStart(value || min || toDateInput(new Date())))
  const today = toDateInput(new Date())
  const months = t('calendar.months').split(',')
  const weekdays = t('calendar.weekdays').split(',')

  const year = view.getFullYear()
  const month = view.getMonth()
  // Dushanbadan boshlanadi
  const offset = (new Date(year, month, 1).getDay() + 6) % 7
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  const key = (d: number) => toDateInput(new Date(year, month, d))
  const shift = (n: number) => setView(new Date(year, month + n, 1, 12))
  const canPrev = !min || toDateInput(new Date(year, month, 0)) >= min
  const canNext = !max || toDateInput(new Date(year, month + 1, 1)) <= max

  return (
    <div className={s.root}>
      <div className={s.head}>
        <button type="button" className={s.nav} onClick={() => shift(-1)} disabled={!canPrev} aria-label="‹">
          <ChevronLeft size={22} />
        </button>
        <span className={s.month}>
          {months[month]} {year}
        </span>
        <button type="button" className={s.nav} onClick={() => shift(1)} disabled={!canNext} aria-label="›">
          <ChevronRight size={22} />
        </button>
      </div>
      <div className={s.grid}>
        {weekdays.map((w) => (
          <span key={w} className={s.weekday}>
            {w}
          </span>
        ))}
        {Array.from({ length: offset }, (_, i) => (
          <span key={`b${i}`} className={s.blank} />
        ))}
        {Array.from({ length: daysInMonth }, (_, i) => {
          const day = i + 1
          const date = key(day)
          const disabled = (min !== undefined && date < min) || (max !== undefined && date > max)
          return (
            <button
              key={date}
              type="button"
              data-day={date}
              disabled={disabled}
              aria-pressed={value === date}
              className={cn(s.day, date === today && s.today, value === date && s.selected)}
              onClick={() => {
                haptic.selection()
                onChange(date)
              }}
            >
              {day}
            </button>
          )
        })}
      </div>
    </div>
  )
}

interface TimePickerProps {
  /** HH:mm yoki '' */
  value: string
  onChange: (time: string) => void
  /** Bu vaqtdan oldingisi tanlanmaydi (HH:mm), masalan bugun uchun hozirgi vaqt */
  min?: string
}

const pad = (n: number) => String(n).padStart(2, '0')
const MINUTES = [0, 15, 30, 45]

/** Katta vaqt tanlagich: avval soat, keyin daqiqa. */
export function TimePicker({ value, onChange, min }: TimePickerProps) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const [hour, minute] = value ? value.split(':').map(Number) : [-1, -1]
  const allowed = (h: number, m: number) => !min || `${pad(h)}:${pad(m)}` >= min
  // Soat tanlansa, birinchi ruxsat etilgan daqiqa qo'yiladi
  const pickHour = (h: number) => {
    haptic.selection()
    const m = minute >= 0 && allowed(h, minute) ? minute : (MINUTES.find((x) => allowed(h, x)) ?? 0)
    onChange(`${pad(h)}:${pad(m)}`)
  }

  return (
    <div className={s.timeRoot}>
      <div className={s.bigTime} data-empty={!value || undefined}>
        {value || '--:--'}
      </div>
      <span className={s.label}>{t('calendar.hour')}</span>
      <div className={s.hours}>
        {Array.from({ length: 24 }, (_, h) => (
          <button
            key={h}
            type="button"
            data-hour={h}
            disabled={!MINUTES.some((m) => allowed(h, m))}
            className={cn(s.cell, hour === h && s.cellActive)}
            onClick={() => pickHour(h)}
          >
            {pad(h)}
          </button>
        ))}
      </div>
      <span className={s.label}>{t('calendar.minute')}</span>
      <div className={s.minutes}>
        {MINUTES.map((m) => (
          <button
            key={m}
            type="button"
            disabled={hour < 0 || !allowed(hour, m)}
            className={cn(s.cell, minute === m && s.cellActive)}
            onClick={() => {
              haptic.selection()
              onChange(`${pad(hour)}:${pad(m)}`)
            }}
          >
            :{pad(m)}
          </button>
        ))}
      </div>
    </div>
  )
}
