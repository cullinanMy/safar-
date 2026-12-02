import { useEffect, useMemo, useState, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { BadgeCheck, Car, CarTaxiFront, ChevronDown, ChevronUp, Clock, Package, SlidersHorizontal, Sparkles, UsersRound } from 'lucide-react'
import { FreeDrivers } from '@/features/availability'
import { useMeQuery } from '@/features/profile'
import { RouteBell } from '@/features/subscriptions'
import { paths, REGIONS, type RegionCode } from '@/shared/config'
import { useErrorMessage, useHaptic, useIntersectionObserver } from '@/shared/hooks'
import { Banner, AmenityPicker, Button, CarWishPicker, Chip, ChipRow, ErrorState, Page, PageLoader, Section, Spinner } from '@/shared/ui'
import { cn } from '@/shared/utils'
import { useListingSearch } from '../api/listings.queries'
import { DateField } from '../components/DateField'
import { ListingCard } from '../components/ListingCard'
import { RouteFields } from '../components/RouteFields'
import { useListingSearchStore } from '../model/listings.store'
import { type ListingKind, type ListingSearchParams, type RequestFilter, TIME_SLOTS, type TimeSlot } from '../model/types'
import s from './pages.module.css'

export default function SearchPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const me = useMeQuery()
  // Rolga qarab qat'iy: haydovchi faqat yo'lovchi buyurtmalarini, yo'lovchi faqat haydovchi safarlarini ko'radi
  const kind: ListingKind = me.data?.role === 'driver' ? 'request' : 'offer'

  const from = useListingSearchStore((st) => st.from)
  const to = useListingSearchStore((st) => st.to)
  const fromDistrict = useListingSearchStore((st) => st.fromDistrict)
  const toDistrict = useListingSearchStore((st) => st.toDistrict)
  const date = useListingSearchStore((st) => st.date)
  const amenities = useListingSearchStore((st) => st.amenities)
  const cars = useListingSearchStore((st) => st.cars)
  const requestFilter = useListingSearchStore((st) => st.requestFilter)
  const setCars = useListingSearchStore((st) => st.setCars)
  const setRequestFilter = useListingSearchStore((st) => st.setRequestFilter)
  const timeSlot = useListingSearchStore((st) => st.timeSlot)
  const setTimeSlot = useListingSearchStore((st) => st.setTimeSlot)
  const gender = useListingSearchStore((st) => st.gender)
  const verifiedOnly = useListingSearchStore((st) => st.verifiedOnly)
  const setVerifiedOnly = useListingSearchStore((st) => st.setVerifiedOnly)
  const setGender = useListingSearchStore((st) => st.setGender)
  const setFrom = useListingSearchStore((st) => st.setFrom)
  const setTo = useListingSearchStore((st) => st.setTo)
  const swap = useListingSearchStore((st) => st.swap)
  const setDate = useListingSearchStore((st) => st.setDate)
  const setAmenities = useListingSearchStore((st) => st.setAmenities)

  // Havoladagi parametrlar filtrga qo'yiladi:
  //   bosh sahifa: /search?kind=offer — faqat tab, tanlangan yo'nalish saqlanadi
  //   bot xabari:  /search?kind=offer&from=x&to=y — yo'nalish ham almashadi
  const [urlParams, setUrlParams] = useSearchParams()
  // Bosh sahifadagi "Buyurtma"/"E'lon berish" orqali kelgan: natijalar tepasida e'lon berish taklifi
  const [wantsToPost] = useState(() => urlParams.get('intent') === 'post')
  useEffect(() => {
    const urlKind = urlParams.get('kind')
    const urlFrom = urlParams.get('from')
    const urlTo = urlParams.get('to')
    if (!urlKind && !urlFrom && !urlTo && !urlParams.get('intent')) return
    const region = (v: string | null) => (REGIONS.includes(v as RegionCode) ? (v as RegionCode) : '')
    if (urlFrom || urlTo) {
      setFrom(region(urlFrom))
      setTo(region(urlTo))
      setDate('')
    }
    setUrlParams({}, { replace: true })
  }, [urlParams, setUrlParams, setFrom, setTo, setDate])

  // Qulayliklar va mashina filtri faqat haydovchi e'lonlariga; pochta/yo'lovchi — buyurtmalarga
  const params = useMemo<ListingSearchParams>(
    () => ({
      kind,
      ...(from && { from }),
      ...(to && { to }),
      ...(from && fromDistrict && { from_district: fromDistrict }),
      ...(to && toDistrict && { to_district: toDistrict }),
      ...(date && { date }),
      ...(kind === 'offer' && amenities.length > 0 && { amenities: amenities.join(',') }),
      ...(kind === 'offer' && cars.length > 0 && { cars: cars.join(',') }),
      ...(kind === 'request' && requestFilter && { parcel: requestFilter === 'parcel' ? 'true' : 'false' }),
      ...(timeSlot && TIME_SLOTS[timeSlot].from && { time_from: TIME_SLOTS[timeSlot].from }),
      ...(timeSlot && TIME_SLOTS[timeSlot].to && { time_to: TIME_SLOTS[timeSlot].to }),
      ...(gender && { gender }),
      ...(kind === 'offer' && verifiedOnly && { verified: 'true' as const }),
    }),
    [kind, from, to, fromDistrict, toDistrict, date, amenities, cars, requestFilter, timeSlot, gender, verifiedOnly],
  )

  const search = useListingSearch(params)

  // "Buyurtma" orqali kelganda natija (yoki "topilmadi") filtrlar ostida qolmasin — o'sha joyga aylantiramiz
  const resultsRef = useRef<HTMLDivElement>(null)
  const scrolled = useRef(false)
  useEffect(() => {
    if (!wantsToPost || scrolled.current || search.isPending) return
    scrolled.current = true
    resultsRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }, [wantsToPost, search.isPending])
  const loadMoreRef = useIntersectionObserver(() => void search.fetchNextPage(), search.hasNextPage && !search.isFetchingNextPage)
  const items = search.data?.pages.flatMap((page) => page.items) ?? []
  const total = search.data?.pages[0]?.total ?? 0
  const postTo = me.data && !me.data.onboarded ? `${paths.onboarding}?next=${paths.listingNew}` : paths.listingNew
  // Yo'lovchi haydovchi qidiradi -> "Buyurtma berish"; haydovchi yo'lovchi qidiradi -> "Safar e'lon qilish"
  const postLabel = kind === 'offer' ? t('listings.orderTaxi') : t('listings.postTrip')
  const activeFilters =
    (timeSlot ? 1 : 0) +
    (gender ? 1 : 0) +
    (kind === 'offer' ? (verifiedOnly ? 1 : 0) + (cars.length > 0 ? 1 : 0) + (amenities.length > 0 ? 1 : 0) : requestFilter ? 1 : 0)
  // tanlangan filtr bo'lsa ochiq boshlanadi — odam nimani cheklaganini ko'rsin
  const [filtersOpen, setFiltersOpen] = useState(activeFilters > 0)

  return (
    <Page title={t(kind === 'offer' ? 'listings.tabOffers' : 'listings.tabRequests')}>
      <RouteFields
        mode="search"
        from={{ region: from, district: fromDistrict }}
        to={{ region: to, district: toDistrict }}
        onFrom={(v) => setFrom(v.region, v.district)}
        onTo={(v) => setTo(v.region, v.district)}
        onSwap={swap}
      />

      {from && to && from !== to && <RouteBell kind={kind} from={from} to={to} />}

      <DateField value={date} onChange={setDate} />

      {/* qo'shimcha filtrlar yopiq turadi — natijalar darhol ko'rinsin; tanlangani bo'lsa tugmada soni */}
      <button
        type="button"
        className={cn(s.filtersToggle, activeFilters > 0 && s.filtersToggleActive)}
        aria-expanded={filtersOpen}
        onClick={() => {
          haptic.selection()
          setFiltersOpen((v) => !v)
        }}
      >
        <SlidersHorizontal size={18} />
        <span className={s.filtersLabel}>{t('listings.filters')}</span>
        {activeFilters > 0 && <span className={s.filtersCount}>{activeFilters}</span>}
        {filtersOpen ? <ChevronUp size={18} /> : <ChevronDown size={18} />}
      </button>

      {filtersOpen && (
        <>
          <Section icon={Clock} title={t('listings.timeOfDay')}>
            <ChipRow wrap>
              {(['', 'morning', 'day', 'evening', 'night'] as TimeSlot[]).map((slot) => (
                <Chip
                  key={slot}
                  active={timeSlot === slot}
                  onClick={() => {
                    haptic.selection()
                    setTimeSlot(slot)
                  }}
                >
                  {slot ? `${TIME_SLOTS[slot].emoji} ${t(`listings.slot_${slot}`)}` : t('listings.anyTime')}
                </Chip>
              ))}
            </ChipRow>
          </Section>

          <Section icon={UsersRound} title={kind === 'offer' ? t('gender.driverTitle') : t('gender.passengerTitle')}>
            <ChipRow>
              {(['', 'female', 'male'] as const).map((g) => (
                <Chip
                  key={g}
                  active={gender === g}
                  onClick={() => {
                    haptic.selection()
                    setGender(g)
                  }}
                >
                  {g ? `${g === 'female' ? '👩' : '👨'} ${t(`gender.${g}`)}` : t('gender.any')}
                </Chip>
              ))}
            </ChipRow>
          </Section>

          {kind === 'offer' && (
            <>
              <Section icon={BadgeCheck} title={t('verify.filterTitle')}>
                <ChipRow>
                  <Chip active={!verifiedOnly} onClick={() => setVerifiedOnly(false)}>
                    {t('gender.any')}
                  </Chip>
                  <Chip
                    active={verifiedOnly}
                    onClick={() => {
                      haptic.selection()
                      setVerifiedOnly(true)
                    }}
                  >
                    ✅ {t('verify.filterOnly')}
                  </Chip>
                </ChipRow>
              </Section>
              <Section icon={Car} title={t('cars.wishTitle')}>
                <CarWishPicker value={cars} onChange={setCars} />
              </Section>
              <Section icon={Sparkles} title={t('listings.amenitiesFilter')}>
                <AmenityPicker layout="scroll" value={amenities} onChange={setAmenities} onToggle={() => haptic.selection()} />
              </Section>
            </>
          )}

          {kind === 'request' && (
            <Section icon={Package} title={t('listings.requestFilter')}>
              <ChipRow>
                {(
                  [
                    ['', t('listings.filterAll')],
                    ['people', `🙋 ${t('listings.filterPeople')}`],
                    ['parcel', `📦 ${t('listings.filterParcel')}`],
                  ] as [RequestFilter, string][]
                ).map(([value, label]) => (
                  <Chip
                    key={value}
                    active={requestFilter === value}
                    onClick={() => {
                      haptic.selection()
                      setRequestFilter(value)
                    }}
                  >
                    {label}
                  </Chip>
                ))}
              </ChipRow>
            </Section>
          )}
        </>
      )}

      <div ref={resultsRef} className={s.anchor} />

      {search.isPending ? (
        <PageLoader />
      ) : search.isError ? (
        <ErrorState message={errorText(search.error)} onRetry={search.refetch} />
      ) : items.length === 0 ? (
        <div className={s.empty}>
          <CarTaxiFront size={44} strokeWidth={1.5} className={s.emptyIcon} />
          <p className={s.emptyTitle}>{kind === 'offer' ? t('listings.emptyOffers') : t('listings.emptyRequests')}</p>
          <p className={s.emptyHint}>{kind === 'offer' ? t('listings.emptyHintOrder') : t('listings.emptyHint')}</p>
          <Button onClick={() => navigate(postTo)}>{postLabel}</Button>
          {kind === 'offer' && <FreeDrivers region={from} />}
        </div>
      ) : (
        <>
          {wantsToPost && (
            <Banner icon={CarTaxiFront} title={t(kind === 'offer' ? 'listings.beforePostOffers' : 'listings.beforePostRequests', { count: total })}>
              {t('listings.beforePostHint')}
            </Banner>
          )}
          <p className={s.count}>
            {t('listings.found', { count: total })}
            {search.isFetching && !search.isFetchingNextPage && <Spinner size={14} />}
          </p>
          <div className={s.list}>
            {items.map((listing) => (
              <ListingCard key={listing.id} listing={listing} />
            ))}
          </div>
          {search.hasNextPage && (
            <div ref={loadMoreRef} className={s.more}>
              {search.isFetchingNextPage ? <Spinner size={22} /> : null}
            </div>
          )}
          {kind === 'offer' && <FreeDrivers region={from} />}
          <div className={s.notFit}>
            <span>{t('listings.notFit')}</span>
            <Button variant={wantsToPost ? 'primary' : 'secondary'} block onClick={() => navigate(postTo)}>
              {postLabel}
            </Button>
          </div>
        </>
      )}
    </Page>
  )
}
