import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { CarFront, Check, Users } from 'lucide-react'
import { type RegionCode, REGIONS } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Button, Chip, ChipRow, Section, Spinner } from '@/shared/ui'
import { formatDate } from '@/shared/utils'
import { useAvailabilityActions, useMyAvailability } from '../api/availability'
import s from './FreeNowCard.module.css'

const HOURS = [2, 4, 8, 24]

/** Haydovchi bosh sahifasi: "Hozir bo'shman" — hudud, joylar, muddat. Yo'nalish so'ralmaydi. */
export function FreeNowCard({ defaultRegion = '' }: { defaultRegion?: RegionCode | '' }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const mine = useMyAvailability()
  const { set, clear } = useAvailabilityActions()
  const [open, setOpen] = useState(false)
  const [region, setRegion] = useState<RegionCode | ''>(defaultRegion)
  const [seats, setSeats] = useState(4)
  const [hours, setHours] = useState(4)

  if (mine.isPending || mine.isError) return null
  const active = mine.data.active ? mine.data.item : undefined

  if (active) {
    return (
      <Section icon={CarFront} title={t('free.activeTitle')} className={s.active}>
        <p className={s.lead}>
          {t('free.activeText', {
            region: t(`regions.${active.region}` as 'regions.toshkent_sh'),
            seats: active.seats,
            until: formatDate(active.until, { hour: '2-digit', minute: '2-digit' }),
          })}
        </p>
        <p className={s.hint}>{t('free.activeHint')}</p>
        <Button
          block
          variant="secondary"
          loading={clear.isPending}
          onClick={() => {
            haptic.impact('light')
            clear.mutate(undefined, { onError: (e) => void showAlert(errorText(e)) })
          }}
        >
          {t('free.busy')}
        </Button>
      </Section>
    )
  }

  if (!open) {
    return (
      <button
        type="button"
        className={s.cta}
        onClick={() => {
          haptic.impact('light')
          setOpen(true)
        }}
      >
        <CarFront size={22} strokeWidth={2} />
        <span className={s.ctaBody}>
          <span className={s.ctaTitle}>{t('free.cta')}</span>
          <span className={s.ctaHint}>{t('free.ctaHint')}</span>
        </span>
      </button>
    )
  }

  return (
    <Section icon={CarFront} title={t('free.cta')}>
      <p className={s.lead}>{t('free.lead')}</p>
      <label className={s.label}>{t('free.where')}</label>
      <select className={s.select} data-empty={region === '' || undefined} value={region} onChange={(e) => setRegion(e.target.value as RegionCode | '')}>
        <option value="" disabled>
          {t('free.where')}
        </option>
        {REGIONS.map((code) => (
          <option key={code} value={code}>
            {t(`regions.${code}`)}
          </option>
        ))}
      </select>
      <label className={s.label}>
        <Users size={16} /> {t('free.seats')}
      </label>
      <ChipRow>
        {[1, 2, 3, 4, 5, 6, 7].map((n) => (
          <Chip
            key={n}
            active={seats === n}
            onClick={() => {
              haptic.selection()
              setSeats(n)
            }}
          >
            {n}
          </Chip>
        ))}
      </ChipRow>
      <label className={s.label}>{t('free.howLong')}</label>
      <ChipRow>
        {HOURS.map((h) => (
          <Chip
            key={h}
            active={hours === h}
            onClick={() => {
              haptic.selection()
              setHours(h)
            }}
          >
            {t('free.hours', { n: h })}
          </Chip>
        ))}
      </ChipRow>
      <div className={s.actions}>
        <Button variant="secondary" onClick={() => setOpen(false)}>
          {t('common.cancel')}
        </Button>
        <Button
          disabled={!region}
          loading={set.isPending}
          onClick={() => {
            if (!region) return
            set.mutate(
              { region, seats, hours },
              {
                onSuccess: () => {
                  haptic.success()
                  setOpen(false)
                },
                onError: (e) => void showAlert(errorText(e)),
              },
            )
          }}
        >
          {set.isPending ? <Spinner size={16} /> : <Check size={18} />} {t('free.confirm')}
        </Button>
      </div>
    </Section>
  )
}
