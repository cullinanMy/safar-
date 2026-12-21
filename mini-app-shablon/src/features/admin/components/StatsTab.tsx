import { useTranslation } from 'react-i18next'
import { CarFront, Share2, TrendingUp, UserPlus, UserX } from 'lucide-react'
import { Link } from 'react-router-dom'
import { toListing } from '@/shared/config'
import { useErrorMessage } from '@/shared/hooks'
import { ErrorState, Section, Spinner } from '@/shared/ui'
import { cn, formatNumber } from '@/shared/utils'
import { useAdminFreeDrivers, useAdminInviters, useAdminNoShows, useAdminShares, useAdminStats } from '../api/admin'
import s from './admin.module.css'

function Tile({ value, label, accent = false }: { value: number; label: string; accent?: boolean }) {
  return (
    <div className={cn(s.tile, accent && s.tileAccent)}>
      <span className={s.tileValue}>{formatNumber(value)}</span>
      <span className={s.tileLabel}>{label}</span>
    </div>
  )
}

export function StatsTab() {
  const { t } = useTranslation()
  const errorText = useErrorMessage()
  const stats = useAdminStats()
  const inviters = useAdminInviters()
  const noShows = useAdminNoShows()
  const shares = useAdminShares()
  const free = useAdminFreeDrivers()

  if (stats.isPending) return <Spinner size={24} />
  if (stats.isError) return <ErrorState message={errorText(stats.error)} onRetry={stats.refetch} />
  const d = stats.data
  const region = (code: string) => t(`regions.${code}` as 'regions.toshkent_sh', { defaultValue: code })

  return (
    <div className={s.stack}>
      <div className={s.grid}>
        <Tile accent value={d.users_total} label={t('admin.stats.usersTotal')} />
        <Tile accent value={d.users_new_today} label={t('admin.stats.newToday')} />
        <Tile value={d.drivers} label={t('admin.stats.drivers')} />
        <Tile value={d.passengers} label={t('admin.stats.passengers')} />
        <Tile value={d.offers_active} label={t('admin.stats.offersActive')} />
        <Tile value={d.requests_active} label={t('admin.stats.requestsActive')} />
        <Tile value={d.listings_new_today} label={t('admin.stats.listingsToday')} />
        <Tile value={d.listings_total} label={t('admin.stats.listingsTotal')} />
        <Tile value={d.users_blocked} label={t('admin.stats.blocked')} />
        <Tile value={d.reports_open} label={t('admin.stats.reportsOpen')} />
        <Tile value={d.verifications_pending} label={t('admin.stats.verifyPending')} />
        <Tile accent value={d.found_via_safar} label={t('admin.stats.foundViaSafar')} />
        <div className={cn(s.tile, s.tileAccent)}>
          <span className={s.tileValue}>{d.rating_avg ? `${d.rating_avg.toFixed(1)} ★` : '—'}</span>
          <span className={s.tileLabel}>{t('admin.stats.rating', { n: d.feedback_total })}</span>
        </div>
      </div>
      <Section icon={TrendingUp} title={t('admin.stats.topRoutes')}>
        {d.top_routes.length === 0 ? (
          <p className={s.total}>{t('common.empty')}</p>
        ) : (
          d.top_routes.map((r) => (
            <div key={`${r.from_region}-${r.to_region}`} className={s.routeRow}>
              <span className={s.routeName}>
                {region(r.from_region)} → {region(r.to_region)}
              </span>
              <span className={s.count}>{formatNumber(r.total)}</span>
            </div>
          ))
        )}
      </Section>
      {noShows.data && noShows.data.length > 0 && (
        <Section icon={UserX} title={t('admin.stats.noShows')}>
          {noShows.data.map((x) => (
            <div key={x.profile_id} className={s.routeRow}>
              <span className={s.routeName}>
                {x.role === 'driver' ? '🚕' : '🙋'} {[x.first_name, x.last_name].filter(Boolean).join(' ') || '—'}
                {x.username && <span className={s.total}> @{x.username}</span>}
              </span>
              <span className={s.count}>{t('admin.stats.noShowsCount', { n: x.total })}</span>
            </div>
          ))}
        </Section>
      )}
      <Section icon={CarFront} title={t('admin.stats.free')}>
        {free.isPending ? (
          <p className={s.total}>…</p>
        ) : free.isError ? null : (
          <>
            <div className={s.grid}>
              <Tile value={free.data.free_now} label={t('admin.stats.freeNow')} accent />
              <Tile value={free.data.marks_recent} label={t('admin.stats.freeMarksWeek')} />
              <Tile value={free.data.drivers_recent} label={t('admin.stats.freeDriversWeek')} />
              <Tile value={free.data.marks_total} label={t('admin.stats.freeMarksTotal')} />
              <Tile value={free.data.calls_recent} label={t('admin.stats.freeCallsWeek')} />
              <Tile value={free.data.found_safar_recent} label={t('admin.stats.freeFoundSafarWeek')} accent />
              <Tile value={free.data.found_other_recent} label={t('admin.stats.freeFoundOtherWeek')} />
              <Tile value={free.data.busy_recent} label={t('admin.stats.freeBusyWeek')} />
            </div>
            {free.data.by_region.length > 0 && (
              <>
                <p className={s.total}>{t('admin.stats.freeByRegion')}</p>
                {free.data.by_region.map((x) => (
                  <div key={x.region} className={s.routeRow}>
                    <span className={s.routeName}>{t(`regions.${x.region}` as 'regions.toshkent_sh')}</span>
                    <span className={s.count}>{formatNumber(x.total)}</span>
                  </div>
                ))}
              </>
            )}
          </>
        )}
      </Section>
      <Section icon={Share2} title={t('admin.stats.shares')}>
        {shares.isPending ? (
          <p className={s.total}>…</p>
        ) : shares.isError ? null : (
          <>
            <div className={s.grid}>
              <Tile value={shares.data.recent} label={t('admin.stats.sharesWeek')} accent />
              <Tile value={shares.data.total} label={t('admin.stats.sharesTotal')} />
              <Tile value={shares.data.sharers} label={t('admin.stats.sharers')} />
            </div>
            {shares.data.top.length > 0 && (
              <>
                <p className={s.total}>{t('admin.stats.sharesTop')}</p>
                {shares.data.top.map((x) => (
                  <Link key={x.listing_id} to={toListing(x.listing_id)} className={s.routeRow}>
                    <span className={s.routeName}>
                      {x.kind === 'offer' ? '🚕' : '🙋'} {t(`regions.${x.from_region}` as 'regions.toshkent_sh')} →{' '}
                      {t(`regions.${x.to_region}` as 'regions.toshkent_sh')}
                      <span className={s.total}> · {x.owner_name}</span>
                    </span>
                    <span className={s.count}>{formatNumber(x.shares)}</span>
                  </Link>
                ))}
              </>
            )}
          </>
        )}
      </Section>
      <Section icon={UserPlus} title={t('admin.stats.inviters')}>
        {!inviters.data?.length ? (
          <p className={s.total}>{inviters.isPending ? '…' : t('admin.stats.invitersEmpty')}</p>
        ) : (
          inviters.data.map((x) => (
            <div key={x.profile_id} className={s.routeRow}>
              <span className={s.routeName}>
                {x.role === 'driver' ? '🚕' : x.role === 'passenger' ? '🙋' : '👤'} {[x.first_name, x.last_name].filter(Boolean).join(' ') || '—'}
                {x.username && <span className={s.total}> @{x.username}</span>}
              </span>
              <span className={s.count}>{formatNumber(x.invited)}</span>
            </div>
          ))
        )}
      </Section>
    </div>
  )
}
