import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router-dom'
import { useMeQuery } from '@/features/profile'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { Chip, ChipRow, EmptyState, ErrorState, Page, PageLoader } from '@/shared/ui'
import { BroadcastTab } from '../components/BroadcastTab'
import { DemandTab } from '../components/DemandTab'
import { DayTab } from '../components/DayTab'
import { ReportsTab } from '../components/ReportsTab'
import { VerifyTab } from '../components/VerifyTab'
import { FeedbackTab } from '../components/FeedbackTab'
import { InboxTab } from '../components/InboxTab'
import { ListingsTab } from '../components/ListingsTab'
import { StatsTab } from '../components/StatsTab'
import { SupportTab } from '../components/SupportTab'
import { UsersTab } from '../components/UsersTab'
import s from '../components/admin.module.css'

const TABS = ['stats', 'inbox', 'day', 'demand', 'verify', 'reports', 'users', 'listings', 'feedback', 'broadcast', 'support'] as const
type Tab = (typeof TABS)[number]

/** Admin panel: statistika, foydalanuvchilar, e'lonlar, xabar yuborish, qo'llab-quvvatlash kartasi. */
export default function AdminPage() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const me = useMeQuery()
  const [params, setParams] = useSearchParams()
  const raw = params.get('tab')
  const tab: Tab = TABS.includes(raw as Tab) ? (raw as Tab) : 'stats'
  const tabsRef = useRef<HTMLDivElement>(null)
  // tanlangan bo'lim ko'rinib tursin (tablar gorizontal aylanadi)
  useEffect(() => {
    tabsRef.current?.querySelector('[aria-pressed="true"]')?.scrollIntoView({ inline: 'center', block: 'nearest' })
  }, [tab, me.data?.is_admin])

  if (me.isPending) return <PageLoader />
  if (me.isError) return <ErrorState message={errorText(me.error)} onRetry={me.refetch} />
  if (!me.data.is_admin) {
    return (
      <Page title={t('admin.title')}>
        <EmptyState message={t('apiErrors.admin_only')} />
      </Page>
    )
  }

  return (
    <Page title={t('admin.title')}>
      <div className={s.tabs} ref={tabsRef}>
        <ChipRow>
          {TABS.map((key) => (
            <Chip
              key={key}
              active={tab === key}
              onClick={() => {
                haptic.selection()
                setParams({ tab: key }, { replace: true })
              }}
            >
              {t(`admin.tabs.${key}`)}
            </Chip>
          ))}
        </ChipRow>
      </div>
      {tab === 'stats' && <StatsTab />}
      {tab === 'inbox' && <InboxTab />}
      {tab === 'day' && <DayTab />}
      {tab === 'demand' && <DemandTab />}
      {tab === 'verify' && <VerifyTab />}
      {tab === 'reports' && <ReportsTab />}
      {tab === 'users' && <UsersTab />}
      {tab === 'listings' && <ListingsTab />}
      {tab === 'feedback' && <FeedbackTab />}
      {tab === 'broadcast' && <BroadcastTab />}
      {tab === 'support' && <SupportTab />}
    </Page>
  )
}
