import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { CalendarDays, X } from 'lucide-react'
import { useHaptic } from '@/shared/hooks'
import { Button, Calendar, Sheet } from '@/shared/ui'
import { addDays, formatDay, toDateInput } from '@/shared/utils'
import s from './DateField.module.css'

const capitalize = (text: string) => text.charAt(0).toUpperCase() + text.slice(1)

interface Props {
  /** YYYY-MM-DD; '' — istalgan kun */
  value: string
  onChange: (date: string) => void
}

/** "Payşanba, 7-noyabr" — bosilsa katta kalendar ochiladi (qidiruv va bosh sahifa). */
export function DateField({ value, onChange }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const [open, setOpen] = useState(false)
  const today = new Date()

  return (
    <>
      <button
        type="button"
        className={s.field}
        onClick={() => {
          haptic.selection()
          setOpen(true)
        }}
      >
        <CalendarDays size={24} strokeWidth={1.6} />
        <span className={s.body}>
          <span className={s.caption}>{t('listings.date')}</span>
          <span className={s.value} data-empty={!value || undefined}>
            {value ? capitalize(formatDay(`${value}T12:00`)) : t('listings.anyDay')}
          </span>
        </span>
        {value && (
          <span
            role="button"
            tabIndex={0}
            className={s.clear}
            aria-label={t('listings.anyDay')}
            onClick={(e) => {
              e.stopPropagation()
              haptic.selection()
              onChange('')
            }}
          >
            <X size={16} />
          </span>
        )}
      </button>
      <Sheet
        open={open}
        onClose={() => setOpen(false)}
        title={t('listings.pickDate')}
        footer={
          <Button
            variant="secondary"
            onClick={() => {
              onChange('')
              setOpen(false)
            }}
          >
            {t('listings.anyDay')}
          </Button>
        }
      >
        <Calendar
          value={value}
          min={toDateInput(today)}
          max={toDateInput(addDays(today, 30))}
          onChange={(date) => {
            onChange(date)
            setOpen(false)
          }}
        />
      </Sheet>
    </>
  )
}
