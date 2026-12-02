import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { ArrowRight, BadgeCheck, Car, MapPin, Package, Phone, Share2, Users } from 'lucide-react'
import { carName, toListing } from '@/shared/config'
import { useHaptic } from '@/shared/hooks'
import { AmenityList } from '@/shared/ui'
import { cn } from '@/shared/utils'
import { listingsQueries } from '../api/listings.queries'
import { carLabel } from '../model/car'
import { districtName } from '../model/districts'
import { describeDeparture, isPast, shortDate } from '../model/departure'
import { useShareListing } from '../model/share'
import type { Listing } from '../model/types'
import s from './ListingCard.module.css'

/** "Bugun (04.11)" / "Ertaga (05.11)" / "6-noyabr, pay" */
export function DayText({ iso }: { iso: string }) {
  const { t } = useTranslation()
  const { label } = describeDeparture(iso)
  const date = shortDate(new Date(iso))
  if (label.kind === 'today') return <>{`${t('listings.today')} (${date})`}</>
  if (label.kind === 'tomorrow') return <>{`${t('listings.tomorrow')} (${date})`}</>
  return <>{label.text}</>
}

/** "Toşkent şahri · Olmazor → Samarqand" */
export function RouteTitle({ listing, className, withPlaces = false }: { listing: Listing; className?: string; withPlaces?: boolean }) {
  const { t, i18n } = useTranslation()
  // Tuman tanlangan bo'lsa uni ko'rsatamiz (viloyat ostida), aniq joy — faqat batafsil sahifada
  const point = (region: string, district: string, place: string) => (
    <span className={s.point}>
      {t(`regions.${region}` as 'regions.toshkent_sh')}
      {district && <span className={s.district}>{districtName(district, i18n.language)}</span>}
      {withPlaces && place && <span className={s.place}> · {place}</span>}
    </span>
  )
  return (
    <span className={cn(s.route, className)}>
      {point(listing.from_region, listing.from_district, listing.from_place)}
      <ArrowRight size={16} className={s.arrow} aria-hidden />
      {point(listing.to_region, listing.to_district, listing.to_place)}
    </span>
  )
}

export function PriceText({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  if (!listing.price) return <span className={s.negotiable}>{t('listings.priceNegotiable')}</span>
  return (
    <span className={s.price}>
      {listing.price.toLocaleString('ru-RU')} {t('listings.currency')}
    </span>
  )
}

export function StatusPill({ listing }: { listing: Listing }) {
  const { t } = useTranslation()
  const closed = listing.status === 'closed'
  const past = isPast(listing.departs_at)
  const active = !closed && !past
  return (
    <span className={cn(s.pill, active && s.pillActive)}>
      {closed ? t('listings.statusClosed') : past ? t('listings.statusPast') : t('listings.statusActive')}
    </span>
  )
}

interface Props {
  listing: Listing
  /** "E'lonlarim"da holat belgisi, qidiruvda qo'ng'iroq tugmasi */
  showStatus?: boolean
}

export function ListingCard({ listing, showStatus = false }: Props) {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const haptic = useHaptic()
  const { t } = useTranslation()
  const { share } = useShareListing()
  const { time } = describeDeparture(listing.departs_at)
  const active = listing.status !== 'closed' && !isPast(listing.departs_at)
  const isOffer = listing.kind === 'offer'
  // Haydovchi: mashinasi; yo'lovchi: qaysi mashinalar mos
  const car = isOffer ? carLabel(listing.owner) : listing.car_brands.map(carName).filter(Boolean).join(', ')

  const open = () => {
    haptic.selection()
    navigate(toListing(listing.id))
  }

  return (
    <article
      className={cn(s.card, (listing.status === 'closed' || isPast(listing.departs_at)) && s.inactive)}
      role="link"
      tabIndex={0}
      onClick={open}
      onKeyDown={(e) => e.key === 'Enter' && open()}
      onTouchStart={() => void queryClient.prefetchQuery(listingsQueries.detail(listing.id, queryClient))}
    >
      <div className={s.top}>
        <div className={s.when}>
          <span className={s.time}>{time}</span>
          <span className={s.day}>
            <DayText iso={listing.departs_at} />
          </span>
        </div>
        {showStatus ? <StatusPill listing={listing} /> : <PriceText listing={listing} />}
      </div>

      <RouteTitle listing={listing} />

      <div className={s.meta}>
        {listing.parcel ? (
          <span className={s.metaIcon}>
            <Package size={15} /> {t('listings.parcel')}
          </span>
        ) : (
          <span className={s.metaIcon}>
            {listing.owner.avatar_url ? <img src={listing.owner.avatar_url} alt="" className={s.miniAvatar} loading="lazy" /> : isOffer ? '🚕' : '🙋'}{' '}
            <span className={s.seats} title={isOffer ? t('listings.seatsLabelOffer') : t('listings.seatsLabelRequest')}>
              <Users size={18} strokeWidth={2.2} />
              <b>{listing.seats}</b>
            </span>
          </span>
        )}
        {listing.owner.verified && (
          <>
            {' · '}
            <span className={s.metaIcon} title={t('verify.badge')}>
              <BadgeCheck size={15} className={s.star} /> {t('verify.badgeShort')}
            </span>
          </>
        )}

        {listing.owner.rating_count > 0 && (
          <>
            {' · '}
            <span className={s.metaIcon} title={t('rating.ownerTitle')}>
              <span className={s.star}>★</span> {listing.owner.rating.toFixed(1)}
              <span className={s.muted}>({listing.owner.rating_count})</span>
            </span>
          </>
        )}
        {listing.owner.gender && (
          <>
            {' · '}
            <span className={s.metaIcon}>
              {listing.owner.gender === 'female' ? '👩' : '👨'} {t(`gender.${listing.owner.gender}`)}
            </span>
          </>
        )}
        {listing.pickup && (
          <>
            {' · '}
            <span className={s.metaIcon}>
              <MapPin size={15} /> {t('listings.pickupShort')}
            </span>
          </>
        )}
        {car && (
          <>
            {' · '}
            <span className={s.metaIcon}>
              <Car size={15} /> {car}
            </span>
          </>
        )}
      </div>

      {(listing.amenities.length > 0 || (!showStatus && !listing.is_mine) || (share && active)) && (
        <div className={s.bottom}>
          <AmenityList codes={listing.amenities} compact />
          <div className={s.actions}>
            {share && active && (
              <button
                type="button"
                className={cn(s.call, s.share)}
                aria-label={t('share.button')}
                onClick={(e) => {
                  e.stopPropagation()
                  haptic.impact('light')
                  share(listing)
                }}
              >
                <Share2 size={20} />
              </button>
            )}
            {!showStatus && !listing.is_mine && (
              // Telegram ichida `tel:` havola ishlamaydi — e'lon sahifasiga olib boramiz, u yerda
              // qo'ng'iroq / nusxalash / Telegram tugmalari va bog'lanish hisobi bor
              <button
                type="button"
                className={s.call}
                aria-label={t('listings.call')}
                onClick={(e) => {
                  e.stopPropagation()
                  haptic.impact('medium')
                  navigate(toListing(listing.id))
                }}
              >
                <Phone size={20} />
              </button>
            )}
          </div>
        </div>
      )}
    </article>
  )
}
