import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { BadgeCheck, Car, CarFront, Phone, Users } from 'lucide-react'
import { carName, toUser } from '@/shared/config'
import { useHaptic } from '@/shared/hooks'
import { Avatar, Section } from '@/shared/ui'
import { formatDate, formatPhone, phoneHref } from '@/shared/utils'
import { availabilityApi, useAvailableDrivers } from '../api/availability'
import s from './FreeDrivers.module.css'

/** Yo'lovchi qidiruvi ostida: shu viloyatda hozir bo'sh haydovchilar — telefoni bilan. */
export function FreeDrivers({ region }: { region: string }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const navigate = useNavigate()
  const q = useAvailableDrivers(region)
  if (!region || q.isPending || q.isError || q.data.length === 0) return null

  return (
    <Section icon={CarFront} title={t('free.listTitle', { count: q.data.length, region: t(`regions.${region}` as 'regions.toshkent_sh') })} className={s.wrap}>
      <p className={s.lead}>{t('free.listHint')}</p>
      <ul className={s.list}>
        {q.data.map((d) => {
          const car = [carName(d.car_brand), d.car_model].filter(Boolean).join(' ')
          return (
            <li key={d.profile_id} className={s.item}>
              <button type="button" className={s.person} onClick={() => navigate(toUser(d.profile_id))}>
                <Avatar src={d.avatar_url} icon={Car} size={44} accent />
                <span className={s.body}>
                  <span className={s.name}>
                    {d.first_name}
                    {d.verified && <BadgeCheck size={16} className={s.verified} />}
                  </span>
                  <span className={s.meta}>
                    {car || t('listings.driver')}
                    {d.rating_count > 0 && <> · ★ {d.rating.toFixed(1)}</>}
                  </span>
                  <span className={s.meta}>
                    <Users size={13} /> {d.seats} · {t('free.untilShort', { until: formatDate(d.until, { hour: '2-digit', minute: '2-digit' }) })}
                  </span>
                  <span className={s.phone}>{formatPhone(d.phone)}</span>
                </span>
              </button>
              <a
                href={phoneHref(d.phone)}
                className={s.call}
                onClick={() => {
                  haptic.impact('medium')
                  // kim qönğiroq qilgani — «Kim bilan ketdingiz?» va statistika uçun
                  availabilityApi.contact(d.profile_id).catch(() => undefined)
                }}
                aria-label={formatPhone(d.phone)}
              >
                <Phone size={20} />
              </a>
            </li>
          )
        })}
      </ul>
    </Section>
  )
}
