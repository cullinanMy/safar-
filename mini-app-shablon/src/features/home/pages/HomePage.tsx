import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router-dom'
import { Car, CarTaxiFront, ChevronRight, CircleHelp, ClipboardList, Megaphone, Search, UserRound, type LucideIcon } from 'lucide-react'
import { DateField, ListingCard, RateUserSheet, RouteFields, useListingSearch, useListingSearchStore } from '@/features/listings'
import { FreeNowCard } from '@/features/availability'
import { NotificationBell } from '@/features/notifications'
import { useMeQuery } from '@/features/profile'
import { SupportCard } from '@/features/support'
import { env, paths } from '@/shared/config'
import { useHaptic, useTelegram } from '@/shared/hooks'
import { Banner, Button, LanguageSwitch, Logo, Spinner } from '@/shared/ui'
import { cn } from '@/shared/utils'
import s from './HomePage.module.css'

function QuickAction({ icon: Icon, label, to }: { icon: LucideIcon; label: string; to: string }) {
  const navigate = useNavigate()
  const haptic = useHaptic()
  return (
    <button
      type="button"
      className={s.action}
      onClick={() => {
        haptic.impact('light')
        navigate(to)
      }}
    >
      <span className={s.actionIcon}>
        <Icon size={22} strokeWidth={2} />
      </span>
      <span className={s.actionLabel}>{label}</span>
    </button>
  )
}

/**
 * Bosh sahifa — qidiruv birinchi: "Qayoqqa boramiz?" + yo'nalish + sana + Qidiriş,
 * tezkor amallar va eng yaqin e'lonlar. Yo'lovchi haydovchilarni, haydovchi yo'lovchilarni ko'radi.
 */
export default function HomePage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const haptic = useHaptic()
  const { isTelegram } = useTelegram()
  const me = useMeQuery()
  const isDriver = me.data?.role === 'driver'
  // «Band böldim» → «Safar orqali topdim» → kim bilan ketganini baholaş
  const [rateFree, setRateFree] = useState(false)
  const lookFor = isDriver ? 'request' : 'offer'

  const from = useListingSearchStore((st) => st.from)
  const to = useListingSearchStore((st) => st.to)
  const fromDistrict = useListingSearchStore((st) => st.fromDistrict)
  const toDistrict = useListingSearchStore((st) => st.toDistrict)
  const date = useListingSearchStore((st) => st.date)
  const setFrom = useListingSearchStore((st) => st.setFrom)
  const setTo = useListingSearchStore((st) => st.setTo)
  const swap = useListingSearchStore((st) => st.swap)
  const setDate = useListingSearchStore((st) => st.setDate)

  // Eng yaqin e'lonlar: hech qanday filtrsiz, faqat qarama-qarshi tomon
  const upcomingParams = useMemo(() => ({ kind: lookFor }) as const, [lookFor])
  const upcoming = useListingSearch(upcomingParams)
  const upcomingItems = (upcoming.data?.pages[0]?.items ?? []).filter((l) => !l.is_mine).slice(0, 4)

  const postTo = me.data && !me.data.onboarded ? `${paths.onboarding}?next=${paths.listingNew}` : paths.listingNew
  const searchTo = `${paths.search}?kind=${lookFor}`
  // Yo'nalish tanlangan bo'lsa avval bor e'lonlar ko'rsatiladi; mos kelmasa — e'lon berish taklif qilinadi
  const orderTo = from && to ? `${searchTo}&intent=post` : postTo

  return (
    <div className={s.root}>
      <header className={s.top}>
        <Logo />
        <span className={s.topRight}>
          <NotificationBell />
          <Link to={paths.help} className={s.help} aria-label={t('help.title')}>
            <CircleHelp size={22} strokeWidth={1.9} />
          </Link>
          <LanguageSwitch />
        </span>
      </header>

      {me.data?.role ? (
        <Link to={`${paths.profile}#role`} className={s.mode} onClick={() => haptic.selection()}>
          {isDriver ? <Car size={18} strokeWidth={2.2} /> : <UserRound size={18} strokeWidth={2.2} />}
          <span className={s.modeText}>{t(isDriver ? 'home.modeDriver' : 'home.modePassenger')}</span>
          <span className={s.modeSwitch}>
            {t('home.modeSwitch')} <ChevronRight size={14} />
          </span>
        </Link>
      ) : (
        me.data && (
          // Rol hali tanlanmagan (yangi foydalanuvchi): ro'yxatdan o'tishga taklif
          <Link to={`${paths.onboarding}?next=${paths.home}`} className={cn(s.mode, s.modeEmpty)} onClick={() => haptic.selection()}>
            <UserRound size={18} strokeWidth={2.2} />
            <span className={s.modeText}>{t('home.modeNone')}</span>
            <span className={s.modeSwitch}>
              {t('home.modePick')} <ChevronRight size={14} />
            </span>
          </Link>
        )
      )}

      <h1 className={s.title}>{isDriver ? t('home.whereToDriver') : t('home.whereTo')}</h1>

      <RouteFields
        mode="search"
        from={{ region: from, district: fromDistrict }}
        to={{ region: to, district: toDistrict }}
        onFrom={(v) => setFrom(v.region, v.district)}
        onTo={(v) => setTo(v.region, v.district)}
        onSwap={swap}
      />

      <DateField value={date} onChange={setDate} />

      <Button
        size="large"
        block
        onClick={() => {
          haptic.impact('medium')
          // Yo'nalish va sana store'da — qidiruv sahifasi o'sha filtr bilan ochiladi
          navigate(searchTo)
        }}
      >
        <Search size={22} strokeWidth={2.25} />
        {t('home.search')}
      </Button>

      {isDriver && me.data?.onboarded && <FreeNowCard defaultRegion={from} onFoundSafar={() => setRateFree(true)} />}
      <RateUserSheet free open={rateFree} onClose={() => setRateFree(false)} />

      <div className={s.actions}>
        <QuickAction icon={isDriver ? Megaphone : CarTaxiFront} label={isDriver ? t('home.post') : t('home.order')} to={orderTo} />
        <QuickAction icon={ClipboardList} label={t('home.myListings')} to={paths.myListings} />
        <QuickAction icon={UserRound} label={t('home.profile')} to={paths.profile} />
      </div>

      <section className={s.upcoming}>
        <div className={s.sectionHead}>
          <h2 className={s.sectionTitle}>{isDriver ? t('home.upcomingRequests') : t('home.upcomingOffers')}</h2>
          <Link to={searchTo} className={s.seeAll}>
            {t('home.seeAll')} <ChevronRight size={16} />
          </Link>
        </div>
        {upcoming.isPending ? (
          <div className={s.center}>
            <Spinner size={22} />
          </div>
        ) : upcomingItems.length === 0 ? (
          <p className={s.empty}>{t('home.noUpcoming')}</p>
        ) : (
          upcomingItems.map((listing) => <ListingCard key={listing.id} listing={listing} />)
        )}
      </section>

      <SupportCard />

      {!isTelegram && !env.MOCK_TELEGRAM && <Banner>{t('common.notInTelegram')}</Banner>}
    </div>
  )
}
