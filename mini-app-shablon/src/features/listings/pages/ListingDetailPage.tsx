import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useLocation, useNavigate, useParams } from 'react-router-dom'
import {
  BadgeCheck,
  Banknote,
  Car,
  CheckCircle2,
  ChevronRight,
  Eye,
  Flag,
  RotateCcw,
  MapPin,
  MessageSquare,
  Navigation,
  Package,
  Repeat,
  Send,
  Share2,
  Sparkles,
  UserRound,
  Users,
} from 'lucide-react'
import { useMeQuery } from '@/features/profile'
import { carName, paths, toAdminListingAudience, toListingAudience, toUser } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { openExternal } from '@/shared/lib/telegram'
import { AmenityList, Avatar, Banner, Button, Card, Chip, ChipRow, ErrorState, Page, PageLoader, Section } from '@/shared/ui'
import { listingsApi } from '../api/listings.api'
import { useListingQuery } from '../api/listings.queries'
import { ContactActions } from '../components/ContactActions'
import { FoundSheet } from '../components/FoundSheet'
import { DayText, PriceText, RouteTitle, StatusPill } from '../components/ListingCard'
import { PickupMap } from '../components/PickupMap'
import { ReportSheet } from '../components/ReportSheet'
import { carLabel } from '../model/car'
import { describeDeparture } from '../model/departure'
import { mapLinks, navigatorLink } from '../model/geo'
import { useShareListing } from '../model/share'
import { cn } from '@/shared/utils'
import s from './pages.module.css'

export default function ListingDetailPage() {
  const { id = '' } = useParams()
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const query = useListingQuery(id)
  const [found, setFound] = useState(false)
  const [showMap, setShowMap] = useState(false)
  const [report, setReport] = useState(false)
  const navigate = useNavigate()
  const me = useMeQuery()
  const location = useLocation()
  const { share } = useShareListing()
  // Yangi e'lon joylangandan keyin: "Guruhlarga ulashing" taklifi
  const created = location.state as { created?: boolean; regular?: boolean } | null
  const justCreated = Boolean(created?.created)

  // Boşqaning eʼlonini oçdi — admin panel «Kim kördi» uçun bir marta yoziladi (egasi/admin backendda hisoblanmaydi)
  const viewed = useRef('')
  const viewId = query.data && !query.data.is_mine ? query.data.id : ''
  useEffect(() => {
    if (!viewId || viewed.current === viewId) return
    viewed.current = viewId
    listingsApi.view(viewId).catch(() => {})
  }, [viewId])

  if (query.isPending) return <PageLoader />
  if (query.isError) return <ErrorState message={errorText(query.error)} onRetry={query.refetch} />

  const listing = query.data
  const isOffer = listing.kind === 'offer'
  const { time } = describeDeparture(listing.departs_at)
  const closed = listing.status === 'closed'
  const car = isOffer ? carLabel(listing.owner) : ''

  const wishes = listing.car_brands.map(carName).filter(Boolean)
  const pickup = listing.pickup
  const canShare = Boolean(share) && !closed
  const doShare = () => {
    haptic.impact('light')
    share?.(listing)
  }

  return (
    <Page title={isOffer ? t('listings.driver') : t('listings.passenger')}>
      {justCreated && created?.regular && listing.is_mine && (
        <Banner icon={Repeat} title={t('recurring.saved')}>
          {t('recurring.savedHint')}
        </Banner>
      )}
      {justCreated && listing.is_mine && canShare && (
        <Banner icon={Send} title={t('share.createdTitle')}>
          {t(isOffer ? 'share.createdOffer' : 'share.createdRequest')}
          <Button block onClick={doShare} className={s.shareNow}>
            <Share2 size={18} /> {t('share.button')}
          </Button>
        </Banner>
      )}
      <Card className={s.detail}>
        <div className={s.detailHead}>
          <span className={s.detailEmoji}>{isOffer ? '🚕' : listing.parcel ? '📦' : '🙋'}</span>
          <StatusPill listing={listing} />
        </div>
        <RouteTitle listing={listing} className={s.detailRoute} withPlaces />
        <div className={s.detailWhen}>
          <span className={s.detailTime}>{time}</span>
          <span className={s.detailDay}>
            <DayText iso={listing.departs_at} />
          </span>
        </div>
        <div className={s.facts}>
          {listing.parcel ? (
            <div className={s.fact}>
              <Package size={20} strokeWidth={1.75} />
              <div>
                <span className={s.factLabel}>{t('listings.what')}</span>
                <span className={s.factValue}>{t('listings.parcel')}</span>
              </div>
            </div>
          ) : (
            <div className={s.fact}>
              <Users size={20} strokeWidth={1.75} />
              <div>
                <span className={s.factLabel}>{isOffer ? t('listings.seatsLabelOffer') : t('listings.seatsLabelRequest')}</span>
                <span className={s.factValue}>{listing.seats}</span>
              </div>
            </div>
          )}
          <div className={s.fact}>
            <Banknote size={20} strokeWidth={1.75} />
            <div>
              <span className={s.factLabel}>{t('listings.priceLabel')}</span>
              <span className={s.factValue}>
                <PriceText listing={listing} />
              </span>
            </div>
          </div>
        </div>
      </Card>

      <Card
        className={cn(s.person, s.personLink)}
        role="link"
        tabIndex={0}
        onClick={() => {
          haptic.selection()
          navigate(toUser(listing.owner.id))
        }}
      >
        <Avatar src={listing.owner.avatar_url} icon={isOffer ? Car : UserRound} size={52} accent />
        <div className={s.personBody}>
          <span className={s.personName}>
            {listing.owner.first_name}
            {listing.owner.verified && (
              <span className={s.verified} title={t('verify.badge')}>
                <BadgeCheck size={18} /> {t('verify.badge')}
              </span>
            )}
          </span>
          <span className={s.personMeta}>
            {[
              listing.owner.gender && `${listing.owner.gender === 'female' ? '👩' : '👨'} ${t(`gender.${listing.owner.gender}`)}`,
              car || (isOffer ? t('listings.driver') : t('listings.passenger')),
            ]
              .filter(Boolean)
              .join(' · ')}
          </span>
          <span className={s.personRating}>
            {listing.owner.rating_count > 0 ? (
              <>
                <span className={s.star}>★</span> {listing.owner.rating.toFixed(1)}{' '}
                <span className={s.ratingCount}>{t('rating.count', { count: listing.owner.rating_count })}</span>
              </>
            ) : (
              <span className={s.ratingCount}>{t('rating.none')}</span>
            )}
          </span>
        </div>
        <ChevronRight size={20} className={s.personChevron} />
      </Card>
      {(listing.is_mine || me.data?.is_admin) && (
        // Egasiga — faqat özining eʼlonida; adminga — hammasida. Boşqa haydovçilarga körinmaydi.
        <Button block variant="secondary" onClick={() => navigate(listing.is_mine ? toListingAudience(listing.id) : toAdminListingAudience(listing.id))}>
          <Eye size={18} /> {t('admin.audience.open')}
        </Button>
      )}

      {pickup && (
        <Section icon={MapPin} title={t('pickup.title')}>
          {pickup.address && <p className={s.pickupAddress}>{pickup.address}</p>}
          {listing.is_mine ? (
            // Yo'lovchi nuqtani o'zi belgilagan — yo'l ko'rsatish kerak emas, faqat tekshirib ko'rish
            <Button block variant="secondary" onClick={() => setShowMap((v) => !v)}>
              {showMap ? t('pickup.hideMap') : t('pickup.showMap')}
            </Button>
          ) : (
            <>
              <Button block size="large" onClick={() => openExternal(navigatorLink(pickup))}>
                <Navigation size={20} /> {t('pickup.navigate')}
              </Button>
              <div className={s.mapLinks}>
                <Button variant="secondary" onClick={() => setShowMap((v) => !v)}>
                  {showMap ? t('pickup.hideMap') : t('pickup.showMap')}
                </Button>
                <Button variant="secondary" onClick={() => openExternal(mapLinks(pickup).google)}>
                  Google Maps
                </Button>
              </div>
            </>
          )}
          {showMap && <PickupMap value={pickup} center={[pickup.lat, pickup.lng]} small />}
        </Section>
      )}

      {wishes.length > 0 && (
        <Section icon={Car} title={t('cars.wishTitle')}>
          <ChipRow wrap>
            {wishes.map((w) => (
              <Chip key={w}>{w}</Chip>
            ))}
          </ChipRow>
        </Section>
      )}

      {listing.amenities.length > 0 && (
        <Section icon={Sparkles} title={isOffer ? t('listings.has') : t('listings.needs')}>
          <AmenityList codes={listing.amenities} />
        </Section>
      )}

      {listing.comment && (
        <Section icon={MessageSquare} title={t('listings.comment')}>
          <p className={s.detailComment}>{listing.comment}</p>
        </Section>
      )}

      {listing.is_mine ? (
        <>
          <p className={s.mineNote}>{t('listings.mine')}</p>
          {closed ? (
            <>
              {listing.close_reason && <p className={s.mineNote}>{t(`found.reason_${listing.close_reason}` as 'found.reason_found_safar')}</p>}
              <Button
                block
                size="large"
                onClick={() => {
                  haptic.impact('light')
                  navigate(paths.listingNew, { state: { repeat: listing } })
                }}
              >
                <RotateCcw size={20} /> {t('repeat.button')}
              </Button>
            </>
          ) : (
            <>
              {canShare && (
                <Button block size="large" variant="secondary" onClick={doShare}>
                  <Share2 size={20} /> {t('share.toGroups')}
                </Button>
              )}
              <p className={s.sectionHint}>{t('found.nudge')}</p>
              <Button
                block
                size="large"
                onClick={() => {
                  haptic.impact('light')
                  setFound(true)
                }}
              >
                <CheckCircle2 size={20} /> {t('found.button')}
              </Button>
            </>
          )}
          <FoundSheet listing={listing} open={found} onClose={() => setFound(false)} />
        </>
      ) : (
        !closed && (
          <Section title={t('listings.contact')}>
            <ContactActions listing={listing} />
          </Section>
        )
      )}
      {!listing.is_mine && (
        <>
          <div className={s.footLinks}>
            {canShare && (
              <button type="button" className={s.reportLink} onClick={doShare}>
                <Share2 size={14} /> {t('share.button')}
              </button>
            )}
            <button type="button" className={s.reportLink} onClick={() => setReport(true)}>
              <Flag size={14} /> {t('report.button')}
            </button>
          </div>
          <ReportSheet listing={listing} open={report} onClose={() => setReport(false)} />
        </>
      )}
    </Page>
  )
}
