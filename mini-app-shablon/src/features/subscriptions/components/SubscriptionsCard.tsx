import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { districtLabel, districtName, districtsOf } from '@/features/listings'
import { ArrowRight, ArrowUpDown, Bell, Plus, X } from 'lucide-react'
import { REGIONS, type RegionCode } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Button, Section, Spinner } from '@/shared/ui'
import { findSubscription, useSubscribe, useSubscriptions, useUnsubscribe, type SubscriptionKind } from '../api/subscriptions'
import { cn } from '@/shared/utils'
import s from './subscriptions.module.css'

interface Props {
  /** Rolga qarab: yo'lovchi haydovchi safarlarini (`offer`), haydovchi yo'lovchi buyurtmalarini (`request`) kuzatadi */
  kind: SubscriptionKind
}

/** Profil sahifasida: obunalar ro'yxati, yangi yo'nalish qo'shish va o'chirish. */
export function SubscriptionsCard({ kind }: Props) {
  const { t, i18n } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const subs = useSubscriptions()
  const subscribe = useSubscribe()
  const unsubscribe = useUnsubscribe()
  const [adding, setAdding] = useState(false)
  const [from, setFrom] = useState<RegionCode | ''>('')
  const [to, setTo] = useState<RegionCode | ''>('')
  const [fromDistrict, setFromDistrict] = useState('')
  const [toDistrict, setToDistrict] = useState('')
  if (subs.isPending || subs.isError) return null
  const items = subs.data.items
  const full = items.length >= subs.data.max
  const exists = Boolean(from && to && findSubscription(subs.data, kind, from, to))
  const canSave = Boolean(from && to && from !== to && !exists)

  const save = () => {
    if (!canSave) return
    subscribe.mutate(
      { kind, from_region: from, to_region: to, from_district: fromDistrict || undefined, to_district: toDistrict || undefined },
      {
        onSuccess: () => {
          haptic.success()
          setAdding(false)
          setFrom('')
          setTo('')
          setFromDistrict('')
          setToDistrict('')
        },
        onError: (e) => void showAlert(errorText(e)),
      },
    )
  }

  const select = (value: RegionCode | '', onChange: (v: RegionCode | '') => void, label: string) => (
    <select
      className={s.select}
      data-empty={value === '' || undefined}
      value={value}
      aria-label={label}
      onChange={(e) => onChange(e.target.value as RegionCode | '')}
    >
      <option value="" disabled>
        {label}
      </option>
      {REGIONS.map((code) => (
        <option key={code} value={code}>
          {t(`regions.${code}`)}
        </option>
      ))}
    </select>
  )

  const districtSelect = (region: RegionCode | '', value: string, onChange: (v: string) => void) => {
    const list = districtsOf(region)
    if (!region || list.length === 0) return null
    return (
      <select className={cn(s.select, s.districtSelect)} data-empty={value === '' || undefined} value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">{t('subs.anyDistrict')}</option>
        {list.map((d) => (
          <option key={d.code} value={d.code}>
            {districtLabel(d, i18n.language)}
          </option>
        ))}
      </select>
    )
  }

  return (
    <Section icon={Bell} title={t('subs.title')}>
      <p className={s.lead}>{t(kind === 'offer' ? 'subs.leadOffer' : 'subs.leadRequest')}</p>
      {items.length > 0 && (
        <ul className={s.list}>
          {items.map((sub) => (
            <li key={sub.id} className={s.item}>
              <span className={s.kind}>{sub.kind === 'offer' ? '🚕' : '🙋'}</span>
              <span className={s.route}>
                <span>
                  {t(`regions.${sub.from_region}` as 'regions.toshkent_sh')}
                  {sub.from_district && <small className={s.district}> · {districtName(sub.from_district, i18n.language)}</small>}
                </span>
                <ArrowRight size={14} />
                <span>
                  {t(`regions.${sub.to_region}` as 'regions.toshkent_sh')}
                  {sub.to_district && <small className={s.district}> · {districtName(sub.to_district, i18n.language)}</small>}
                </span>
              </span>
              <button
                type="button"
                className={s.remove}
                aria-label={t('subs.remove')}
                disabled={unsubscribe.isPending}
                onClick={() => {
                  haptic.impact('light')
                  unsubscribe.mutate(sub.id)
                }}
              >
                {unsubscribe.isPending && unsubscribe.variables === sub.id ? <Spinner size={16} /> : <X size={16} />}
              </button>
            </li>
          ))}
        </ul>
      )}

      {adding ? (
        <div className={s.form}>
          <div className={s.pair}>
            {select(
              from,
              (v) => {
                setFrom(v)
                setFromDistrict('')
              },
              t('listings.from'),
            )}
            {districtSelect(from, fromDistrict, setFromDistrict)}
            <button
              type="button"
              className={s.swap}
              aria-label="⇅"
              onClick={() => {
                haptic.selection()
                setFrom(to)
                setTo(from)
                setFromDistrict(toDistrict)
                setToDistrict(fromDistrict)
              }}
            >
              <ArrowUpDown size={16} />
            </button>
            {select(
              to,
              (v) => {
                setTo(v)
                setToDistrict('')
              },
              t('listings.to'),
            )}
            {districtSelect(to, toDistrict, setToDistrict)}
          </div>
          {exists && <p className={s.hint}>{t('subs.exists')}</p>}
          <div className={s.actions}>
            <Button variant="secondary" onClick={() => setAdding(false)}>
              {t('common.cancel')}
            </Button>
            <Button onClick={save} disabled={!canSave} loading={subscribe.isPending}>
              {t('subs.save')}
            </Button>
          </div>
        </div>
      ) : (
        <Button
          variant="secondary"
          block
          disabled={full}
          onClick={() => {
            haptic.impact('light')
            setAdding(true)
          }}
        >
          <Plus size={18} /> {full ? t('subs.full', { n: subs.data.max }) : t('subs.add')}
        </Button>
      )}
      <p className={s.hint}>{t('subs.hint', { n: subs.data.max })}</p>
    </Section>
  )
}
