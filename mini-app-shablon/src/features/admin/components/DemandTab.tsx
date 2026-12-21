import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { SearchX } from 'lucide-react'
import { districtName } from '@/features/listings'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { Chip, ChipRow, EmptyState, ErrorState, Section, Spinner } from '@/shared/ui'
import { formatDate, formatNumber } from '@/shared/utils'
import { useSearchMisses } from '../api/admin'
import s from './admin.module.css'

/** Natijasiz qidiruvlar: qaysi yo'nalishda odam izlagan-u, e'lon bo'lmagan. */
export function DemandTab() {
  const { t, i18n } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const [days, setDays] = useState(7)
  const misses = useSearchMisses(days)
  const region = (code: string) => t(`regions.${code}` as 'regions.toshkent_sh', { defaultValue: code })
  // "Navoiy, Uçquduq tumani"; tuman tanlanmagan bölsa — "Navoiy (butun viloyat)"
  const place = (r: string, d: string) => (d ? `${region(r)}, ${districtName(d, i18n.language) || d}` : `${region(r)} ${t('admin.demand.wholeRegion')}`)

  return (
    <div className={s.stack}>
      <Section icon={SearchX} title={t('admin.demand.title')}>
        <p className={s.total}>{t('admin.demand.hint')}</p>
        <ChipRow>
          {[1, 7, 30].map((d) => (
            <Chip
              key={d}
              active={days === d}
              onClick={() => {
                haptic.selection()
                setDays(d)
              }}
            >
              {t('admin.demand.days', { n: d })}
            </Chip>
          ))}
        </ChipRow>
      </Section>
      {misses.isPending ? (
        <Spinner size={24} />
      ) : misses.isError ? (
        <ErrorState message={errorText(misses.error)} onRetry={misses.refetch} />
      ) : misses.data.length === 0 ? (
        <EmptyState message={t('admin.demand.empty')} />
      ) : (
        misses.data.map((m) => (
          <div key={`${m.kind}-${m.from_region}-${m.from_district}-${m.to_region}-${m.to_district}`} className={s.row}>
            <div className={s.rowHead}>
              {/* Tuman nomlari uzun — ikki qatorda, kesilmasin */}
              <span className={s.demandRoute}>
                <span>{place(m.from_region, m.from_district)}</span>
                <span>→ {place(m.to_region, m.to_district)}</span>
              </span>
              <span className={s.badge}>{m.kind === 'offer' ? t('admin.demand.needDrivers') : t('admin.demand.needPassengers')}</span>
            </div>
            <div className={s.meta}>
              <span>
                <b className={s.count}>{formatNumber(m.searches)}</b> {t('admin.demand.searches')}
              </span>
              <span>{t('admin.demand.people', { n: m.people })}</span>
              {m.upcoming > 0 && <span>{t('admin.demand.upcoming', { n: m.upcoming })}</span>}
              <span>{formatDate(m.last_at, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })}</span>
            </div>
          </div>
        ))
      )}
    </div>
  )
}
