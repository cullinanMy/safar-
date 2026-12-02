import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Check, LocateFixed, MapPin } from 'lucide-react'
import { useHaptic } from '@/shared/hooks'
import { getCurrentLocation, showAlert } from '@/shared/lib/telegram'
import { Button, Input, Sheet, Spinner } from '@/shared/ui'
import { inUzbekistan, type Point, reverseGeocode } from '../model/geo'
import type { PickupValue } from '../model/pickup'
import { PickupMap } from './PickupMap'
import s from './PickupField.module.css'

interface Props {
  value: PickupValue
  onChange: (v: PickupValue) => void
  /** Xarita markazi (viloyat) */
  center: [number, number]
  language: string
}

/**
 * Olib ketish joyi — xaritaga kirmasdan: bitta tugma bilan GPS, manzil matn bo'lib chiqadi,
 * yoniga mo'ljal yoziladi. Xarita faqat "o'zgartirish" bosilsa, katta oynada.
 */
export function PickupField({ value, onChange, center, language }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const [busy, setBusy] = useState(false)
  const [mapOpen, setMapOpen] = useState(false)
  const [draft, setDraft] = useState<Point | null>(null)

  const applyPoint = async (p: Point) => {
    onChange({ ...value, point: p, address: '' })
    const addr = await reverseGeocode(p, language.startsWith('ru') ? 'ru' : 'uz')
    onChange({ ...value, point: p, address: addr })
  }

  const locate = async () => {
    setBusy(true)
    haptic.impact('light')
    const p = await getCurrentLocation()
    setBusy(false)
    if (!p) {
      void showAlert(t('pickup.noGeo'))
      return
    }
    if (!inUzbekistan(p)) {
      void showAlert(t('pickup.outside'))
      return
    }
    haptic.success()
    await applyPoint(p)
  }

  return (
    <div className={s.box}>
      {value.point ? (
        <div className={s.chosen}>
          <Check size={20} color="var(--color-accent)" />
          <span className={s.chosenText}>
            <span className={s.chosenTitle}>{value.address || t('pickup.chosen')}</span>
            <span className={s.chosenHint}>{t('pickup.driverSees')}</span>
            <span className={s.links}>
              <button
                type="button"
                className={s.link}
                onClick={() => {
                  setDraft(value.point)
                  setMapOpen(true)
                }}
              >
                {t('pickup.editOnMap')}
              </button>
              <button type="button" className={s.link} onClick={() => onChange({ ...value, point: null, address: '' })}>
                {t('pickup.remove')}
              </button>
            </span>
          </span>
        </div>
      ) : (
        <>
          <button type="button" className={s.locate} disabled={busy} onClick={locate}>
            {busy ? <Spinner size={18} /> : <LocateFixed size={20} />} {t('pickup.sendMy')}
          </button>
          <button
            type="button"
            className={s.link}
            onClick={() => {
              setDraft(null)
              setMapOpen(true)
            }}
          >
            <MapPin size={14} /> {t('pickup.open')}
          </button>
        </>
      )}
      <Input
        maxLength={160}
        placeholder={t('pickup.landmark')}
        value={value.landmark}
        onChange={(e) => onChange({ ...value, landmark: e.target.value })}
      />

      <Sheet
        open={mapOpen}
        onClose={() => setMapOpen(false)}
        title={t('pickup.title')}
        footer={
          <>
            <Button variant="secondary" onClick={() => setMapOpen(false)}>
              {t('common.cancel')}
            </Button>
            <Button
              disabled={!draft}
              onClick={() => {
                setMapOpen(false)
                if (draft) void applyPoint(draft)
              }}
            >
              {t('common.save')}
            </Button>
          </>
        }
      >
        <div className={s.mapWrap}>
          <PickupMap value={draft} onChange={setDraft} center={value.point ? [value.point.lat, value.point.lng] : center} tall />
        </div>
      </Sheet>
    </div>
  )
}
