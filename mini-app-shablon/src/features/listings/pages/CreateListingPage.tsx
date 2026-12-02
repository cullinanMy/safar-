import { useState } from 'react'
import { useLocation } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { Banknote, CalendarDays, Car, Clock, MapPin, MessageSquare, Phone, Repeat, Sparkles, Users } from 'lucide-react'
import { type Profile, useMeQuery } from '@/features/profile'
import { ApiError } from '@/shared/api'
import { type AmenityCode, paths, toListing } from '@/shared/config'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import {
  AmenityPicker,
  BottomBar,
  Calendar,
  CarWishPicker,
  Chip,
  ChipRow,
  ErrorState,
  Input,
  Page,
  PageLoader,
  Section,
  SegmentedControl,
  Textarea,
  TimePicker,
} from '@/shared/ui'
import { addDays, cn, formatDay, formatPhone, toDateInput, toTimeInput } from '@/shared/utils'
import { useCreateListingMutation } from '../api/listings.queries'
import { ALL_WEEKDAYS, useCreateRecurring } from '../api/recurring'
import { PickupField } from '../components/PickupField'
import { type Place, RouteFields } from '../components/RouteFields'
import { WeekdayPicker } from '../components/WeekdayPicker'
import { combineDateTime } from '../model/departure'
import { REGION_CENTERS } from '../model/geo'
import { type PickupValue, pickupText } from '../model/pickup'
import { useListingSearchStore } from '../model/listings.store'
import type { Listing, ListingKind, RegionCode } from '../model/types'
import s from './pages.module.css'

export default function CreateListingPage() {
  const me = useMeQuery()
  const errorText = useErrorMessage()

  if (me.isPending) return <PageLoader />
  if (me.isError) return <ErrorState message={errorText(me.error)} onRetry={me.refetch} />
  if (!me.data.onboarded) return <Navigate to={`${paths.onboarding}?next=${paths.listingNew}`} replace />
  return <CreateListingForm profile={me.data} />
}

const PRICE_PRESETS = [80_000, 100_000, 120_000, 150_000, 200_000]

function CreateListingForm({ profile }: { profile: Profile }) {
  const { t, i18n } = useTranslation()
  const navigate = useNavigate()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const create = useCreateListingMutation()
  const createRecurring = useCreateRecurring()

  const kind: ListingKind = profile.role === 'driver' ? 'offer' : 'request'
  const isOffer = kind === 'offer'

  // Qidiruvda tanlangan yo'nalish va sana formaga ham tushadi
  const searchFrom = useListingSearchStore((st) => st.from)
  const searchTo = useListingSearchStore((st) => st.to)
  const searchFromDistrict = useListingSearchStore((st) => st.fromDistrict)
  const searchToDistrict = useListingSearchStore((st) => st.toDistrict)
  const searchDate = useListingSearchStore((st) => st.date)

  // "Qayta joylash": yopilgan e'lon qiymatlari formaga tushadi (sana/vaqt tanlanadi)
  const repeat = (useLocation().state as { repeat?: Listing } | null)?.repeat
  const rep = repeat && repeat.kind === kind ? repeat : undefined

  // Render toza bo'lishi uchun "hozir" bir marta olinadi; submit paytida qayta tekshiriladi
  const [openedAt] = useState(() => Date.now())
  const today = toDateInput(new Date(openedAt))
  const [parcel, setParcel] = useState(rep?.parcel ?? false)
  const [from, setFrom] = useState<Place>(
    rep ? { region: rep.from_region, district: rep.from_district, place: rep.from_place } : { region: searchFrom, district: searchFromDistrict },
  )
  const [to, setTo] = useState<Place>(
    rep ? { region: rep.to_region, district: rep.to_district, place: rep.to_place } : { region: searchTo, district: searchToDistrict },
  )
  const [date, setDate] = useState(searchDate && searchDate >= today ? searchDate : today)
  const [time, setTime] = useState(rep ? toTimeInput(new Date(rep.departs_at)) : '')
  const [seats, setSeats] = useState(rep?.seats ?? (isOffer ? 4 : 1))
  const [amenities, setAmenities] = useState<AmenityCode[]>(rep ? rep.amenities : isOffer ? (profile.amenities ?? []) : [])
  const [cars, setCars] = useState<string[]>(rep?.car_brands ?? [])
  const [pickup, setPickup] = useState<PickupValue>(
    rep?.pickup
      ? { point: { lat: rep.pickup.lat, lng: rep.pickup.lng }, address: rep.pickup.address, landmark: '' }
      : { point: null, address: '', landmark: '' },
  )
  const [price, setPrice] = useState(rep?.price ? rep.price.toLocaleString('ru-RU') : '')
  const [comment, setComment] = useState(rep?.comment ?? '')
  const [touched, setTouched] = useState(false)
  // Doimiy reys: shu e'lon + tanlangan kunlarda bot har kuni kechqurun so'raydi
  const [regular, setRegular] = useState(false)
  const [weekdays, setWeekdays] = useState(ALL_WEEKDAYS)

  // Bugun uchun o'tgan vaqtni tanlab bo'lmaydi
  const minTime = date === today ? toTimeInput(new Date(openedAt)) : undefined
  const sameRoute =
    from.region !== '' &&
    from.region === to.region &&
    (from.district ?? '') === (to.district ?? '') &&
    (from.place ?? '').trim().toLowerCase() === (to.place ?? '').trim().toLowerCase()
  const departs = time ? combineDateTime(date, time) : null
  const pastTime = departs !== null && departs.getTime() < openedAt - 10 * 60 * 1000
  const routeError =
    (touched && (from.region === '' || to.region === '') && t('newListing.selectRegion')) || (sameRoute && t('newListing.sameRoute')) || undefined
  const valid = from.region !== '' && to.region !== '' && !sameRoute && time !== '' && !pastTime
  const priceNumber = Number(price.replace(/\D/g, '')) || 0
  const setPriceNumber = (n: number) => setPrice(n ? n.toLocaleString('ru-RU') : '')

  const timeMissing = time === '' || pastTime
  const daysMissing = regular && weekdays === 0

  const submit = () => {
    setTouched(true)
    const at = time ? combineDateTime(date, time) : null
    if (!valid || !at || create.isPending || daysMissing) {
      haptic.error()
      // to'ldirilmagan birinchi joyga olib boramiz — u qizil ramkada ko'rinadi
      const target = from.region === '' || to.region === '' || sameRoute ? 'f-route' : timeMissing ? 'f-time' : daysMissing ? 'f-days' : null
      if (target) document.getElementById(target)?.scrollIntoView({ behavior: 'smooth', block: 'center' })
      return
    }
    const template = {
      kind,
      from_region: from.region as RegionCode,
      from_place: from.place?.trim() || undefined,
      to_region: to.region as RegionCode,
      to_place: to.place?.trim() || undefined,
      from_district: from.district || undefined,
      to_district: to.district || undefined,
      seats: parcel ? 1 : seats,
      price: priceNumber,
      comment: comment.trim() || undefined,
      amenities: parcel ? [] : amenities,
      ...(!isOffer && {
        parcel,
        car_brands: cars.length ? cars : undefined,
        ...(pickup.point && { pickup_lat: pickup.point.lat, pickup_lng: pickup.point.lng }),
        ...(pickupText(pickup) && { pickup_address: pickupText(pickup) }),
      }),
    }
    create.mutate(
      { ...template, departs_at: at.toISOString() },
      {
        onSuccess: async (listing) => {
          haptic.success()
          if (regular) {
            try {
              await createRecurring.mutateAsync({ ...template, depart_time: time, weekdays })
            } catch (e) {
              await showAlert(`${t('recurring.saveFailed')}\n${errorText(e)}`)
            }
          }
          navigate(toListing(listing.id), { replace: true, state: { created: true, regular } })
        },
        onError: () => haptic.error(),
      },
    )
  }

  const apiField = create.error instanceof ApiError ? create.error.field : undefined
  const seatOptions = isOffer ? [1, 2, 3, 4, 5, 6, 7] : [1, 2, 3, 4]
  const title = isOffer ? t('newListing.titleOffer') : parcel ? t('newListing.titleParcel') : t('newListing.titleRequest')
  const priceTitle = isOffer ? t('newListing.priceOffer') : parcel ? t('newListing.priceParcel') : t('newListing.priceRequest')

  return (
    <Page title={title} withBottomBar>
      {!isOffer && (
        <SegmentedControl
          value={parcel ? 'parcel' : 'me'}
          options={[
            { value: 'me', label: `🙋 ${t('newListing.whoMe')}` },
            { value: 'parcel', label: `📦 ${t('newListing.whoParcel')}` },
          ]}
          onChange={(v) => {
            haptic.selection()
            setParcel(v === 'parcel')
          }}
        />
      )}
      {parcel && <p className={s.sectionHint}>{t('newListing.parcelHint')}</p>}

      <RouteFields id="f-route" mode="form" from={from} to={to} onFrom={setFrom} onTo={setTo} error={routeError} />

      <Section icon={CalendarDays} title={t('newListing.date')}>
        <Calendar
          value={date}
          min={today}
          max={toDateInput(addDays(new Date(openedAt), 30))}
          onChange={(d) => {
            setDate(d)
            // bugunga o'tilsa va vaqt o'tib ketgan bo'lsa — qayta tanlansin
            if (d === today && time && time < toTimeInput(new Date())) setTime('')
          }}
        />
      </Section>

      <Section
        id="f-time"
        icon={Clock}
        title={t('newListing.time')}
        className={cn(((touched && time === '') || pastTime) && s.invalid)}
        aside={<span className={s.sectionHint}>{formatDay(`${date}T12:00`, 'short')}</span>}
      >
        <TimePicker value={time} onChange={setTime} min={minTime} />
        {((touched && time === '') || pastTime) && <p className={s.fieldError}>{pastTime ? t('newListing.pastTime') : t('newListing.time')}</p>}
      </Section>

      <Section id="f-days" icon={Repeat} title={t('recurring.title')} className={cn(touched && daysMissing && s.invalid)}>
        <SegmentedControl
          value={regular ? 'regular' : 'once'}
          options={[
            { value: 'once', label: t('recurring.once') },
            { value: 'regular', label: `🔁 ${t('recurring.regular')}` },
          ]}
          onChange={(v) => {
            haptic.selection()
            setRegular(v === 'regular')
          }}
        />
        {regular && (
          <>
            <div className={s.weekdays}>
              <WeekdayPicker value={weekdays} onChange={setWeekdays} />
            </div>
            {weekdays === 0 ? <p className={s.fieldError}>{t('recurring.pickDays')}</p> : <p className={s.sectionHint}>{t('recurring.hint')}</p>}
          </>
        )}
      </Section>

      {!parcel && (
        <Section icon={Users} title={isOffer ? t('newListing.seatsOffer') : t('newListing.seatsRequest')}>
          <ChipRow>
            {seatOptions.map((n) => (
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
        </Section>
      )}

      <Section icon={Banknote} title={priceTitle}>
        <div className={s.priceRow}>
          <Input
            inputMode="numeric"
            className={s.priceInput}
            placeholder={t('newListing.pricePlaceholder')}
            value={price}
            onChange={(e) => setPriceNumber(Number(e.target.value.replace(/\D/g, '').slice(0, 8)))}
          />
          <span className={s.priceCurrency}>{t('listings.currency')}</span>
        </div>
        <ChipRow>
          {PRICE_PRESETS.map((n) => (
            <Chip
              key={n}
              active={priceNumber === n}
              onClick={() => {
                haptic.selection()
                setPriceNumber(priceNumber === n ? 0 : n)
              }}
            >
              {n.toLocaleString('ru-RU')}
            </Chip>
          ))}
        </ChipRow>
        <p className={s.sectionHint}>{t('newListing.priceHint')}</p>
        {apiField === 'price' && <p className={s.fieldError}>{errorText(create.error)}</p>}
      </Section>

      {!isOffer && (
        <Section icon={Car} title={t('cars.wishTitle')}>
          <p className={s.sectionHint}>{t('cars.wishHint')}</p>
          <CarWishPicker value={cars} onChange={setCars} />
        </Section>
      )}

      {!isOffer && (
        <Section icon={MapPin} title={t('pickup.title')}>
          <p className={s.sectionHint}>{t('pickup.hint')}</p>
          <PickupField value={pickup} onChange={setPickup} center={REGION_CENTERS[(from.region || 'toshkent_sh') as RegionCode]} language={i18n.language} />
        </Section>
      )}

      {!parcel && (
        <Section icon={Sparkles} title={isOffer ? t('newListing.amenitiesOffer') : t('newListing.amenitiesRequest')}>
          {isOffer && profile.amenities?.length > 0 && <p className={s.sectionHint}>{t('newListing.amenitiesOfferHint')}</p>}
          <AmenityPicker value={amenities} onChange={setAmenities} onToggle={() => haptic.selection()} />
        </Section>
      )}

      <Section icon={MessageSquare} title={t('newListing.comment')}>
        <Textarea
          maxLength={500}
          rows={2}
          placeholder={parcel ? t('newListing.parcelCommentPlaceholder') : t('newListing.commentPlaceholder')}
          value={comment}
          onChange={(e) => setComment(e.target.value)}
        />
      </Section>

      <Section icon={Phone} title={t('newListing.phone')}>
        <div className={s.phoneRow}>
          <span className={s.phoneValue}>{formatPhone(profile.phone)}</span>
          <Link to={paths.profile} className={s.phoneLink}>
            {t('newListing.changeInProfile')}
          </Link>
        </div>
        <p className={s.sectionHint}>{t('newListing.phoneNote')}</p>
      </Section>

      {create.isError && apiField !== 'price' && <p className={s.formError}>{errorText(create.error)}</p>}

      <BottomBar onClick={submit} loading={create.isPending || createRecurring.isPending}>
        {isOffer ? t('newListing.submitOffer') : parcel ? t('newListing.submitParcel') : t('newListing.submitRequest')}
      </BottomBar>
    </Page>
  )
}
