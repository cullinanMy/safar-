import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Flag } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Button, Chip, ChipRow, EmptyState, ErrorState, Section, Sheet, Spinner, Textarea } from '@/shared/ui'
import { cn, formatDate, formatPhone, phoneHref } from '@/shared/utils'
import { useAdminReports, useAdminStats, useResolveReport, useSetBlocked } from '../api/admin'
import type { AdminReport } from '../model/types'
import s from './admin.module.css'

/** Foydalanuvchilar shikoyatlari: ko'rib chiqish, yopish, aybdorni bloklash. */
export function ReportsTab() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const [status, setStatus] = useState<'open' | 'resolved'>('open')
  const stats = useAdminStats()
  const list = useAdminReports(status)
  const items = list.data?.pages.flatMap((p) => p.items) ?? []

  return (
    <div className={s.stack}>
      <Section icon={Flag} title={t('admin.reports.title')}>
        <p className={s.total}>{t('admin.reports.hint')}</p>
        {stats.data && <p className={s.total}>{t('admin.reports.openCount', { n: stats.data.reports_open })}</p>}
      </Section>
      <ChipRow>
        {(['open', 'resolved'] as const).map((st) => (
          <Chip
            key={st}
            active={status === st}
            onClick={() => {
              haptic.selection()
              setStatus(st)
            }}
          >
            {t(`admin.reports.${st}`)}
          </Chip>
        ))}
      </ChipRow>
      {list.isPending ? (
        <Spinner size={24} />
      ) : list.isError ? (
        <ErrorState message={errorText(list.error)} onRetry={list.refetch} />
      ) : items.length === 0 ? (
        <EmptyState message={t('admin.reports.empty')} />
      ) : (
        <>
          {items.map((r) => (
            <ReportRow key={r.id} report={r} />
          ))}
          {list.hasNextPage && (
            <Button variant="secondary" loading={list.isFetchingNextPage} onClick={() => list.fetchNextPage()}>
              {t('admin.more')}
            </Button>
          )}
        </>
      )}
    </div>
  )
}

function ReportRow({ report: r }: { report: AdminReport }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const resolve = useResolveReport()
  const setBlocked = useSetBlocked()
  const [asking, setAsking] = useState(false)
  const [reason, setReason] = useState<string>(t(`report.reason_${r.reason}`))
  const target = r.target_name || `ID ${r.target_telegram_id}`

  const block = () =>
    setBlocked.mutate(
      { id: r.target_id, blocked: true, reason: reason.trim() },
      {
        onSuccess: () => {
          haptic.success()
          setAsking(false)
          if (r.status === 'open') resolve.mutate(r.id)
        },
        onError: (e) => void showAlert(errorText(e)),
      },
    )

  return (
    <div className={s.row}>
      <div className={s.rowHead}>
        <span className={s.name}>{t(`report.reason_${r.reason}`)}</span>
        {r.status === 'resolved' && <span className={s.badge}>{t('admin.reports.resolved')}</span>}
        {r.target_blocked && <span className={cn(s.badge, s.badgeDanger)}>{t('admin.users.blocked')}</span>}
        {r.target_reports > 1 && <span className={cn(s.badge, s.badgeDanger)}>×{r.target_reports}</span>}
      </div>
      {r.comment && <p className={s.comment}>{r.comment}</p>}
      <div className={s.meta}>
        <span>
          {t('admin.reports.target')}: <b>{target}</b>
          {r.target_username && ` @${r.target_username}`}
        </span>
        {r.target_phone && <a href={phoneHref(r.target_phone)}>{formatPhone(r.target_phone)}</a>}
      </div>
      <div className={s.meta}>
        <span>
          {t('admin.reports.from')}: {r.reporter_name || `ID ${r.reporter_telegram_id}`}
        </span>
        <span>{formatDate(r.created_at, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })}</span>
      </div>
      {r.status === 'open' && (
        <div className={cn(s.actions, s.actionsWrap)}>
          <Button
            variant="secondary"
            loading={resolve.isPending}
            onClick={() => resolve.mutate(r.id, { onSuccess: () => haptic.success(), onError: (e) => void showAlert(errorText(e)) })}
          >
            {t('admin.reports.resolve')}
          </Button>
          {!r.target_blocked && (
            <Button variant="danger" onClick={() => setAsking(true)}>
              {t('admin.reports.block')}
            </Button>
          )}
        </div>
      )}
      <Sheet
        open={asking}
        onClose={() => setAsking(false)}
        title={t('admin.users.blockTitle', { name: target })}
        footer={
          <>
            <Button variant="secondary" onClick={() => setAsking(false)}>
              {t('common.cancel')}
            </Button>
            <Button variant="danger" loading={setBlocked.isPending} onClick={block}>
              {t('admin.users.block')}
            </Button>
          </>
        }
      >
        <p className={s.total}>{t('admin.users.blockHint')}</p>
        <Textarea rows={3} maxLength={300} placeholder={t('admin.users.reasonPlaceholder')} value={reason} onChange={(e) => setReason(e.target.value)} />
      </Sheet>
    </div>
  )
}
