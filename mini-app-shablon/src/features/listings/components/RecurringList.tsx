import { useTranslation } from 'react-i18next'
import { ArrowRight, Pause, Play, Repeat, Trash2 } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert, showConfirm } from '@/shared/lib/telegram'
import { Section, Spinner } from '@/shared/ui'
import { cn } from '@/shared/utils'
import { useRecurringActions, useRecurringTrips } from '../api/recurring'
import { useWeekdaysText } from '../model/weekdays'
import s from './RecurringList.module.css'

/** "E'lonlarim" tepasida: doimiy reyslar — to'xtatish/davom ettirish, o'chirish. */
export function RecurringList() {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const list = useRecurringTrips()
  const { setActive, remove } = useRecurringActions()
  const days = useWeekdaysText()
  if (list.isPending || list.isError || list.data.items.length === 0) return null
  const region = (code: string) => t(`regions.${code}` as 'regions.toshkent_sh')

  return (
    <Section icon={Repeat} title={t('recurring.listTitle')}>
      <p className={s.lead}>{t('recurring.listHint')}</p>
      <ul className={s.list}>
        {list.data.items.map((r) => {
          const busy = (setActive.isPending && setActive.variables?.id === r.id) || (remove.isPending && remove.variables === r.id)
          return (
            <li key={r.id} className={cn(s.item, !r.active && s.paused)}>
              <div className={s.body}>
                <span className={s.route}>
                  <span>{region(r.from_region)}</span> <ArrowRight size={14} /> <span>{region(r.to_region)}</span>
                </span>
                <span className={s.meta}>
                  <b className={s.time}>{r.depart_time}</b> · {days(r.weekdays)}
                  {!r.active && <span className={s.badge}>{t('recurring.paused')}</span>}
                </span>
              </div>
              {busy ? (
                <Spinner size={18} />
              ) : (
                <div className={s.actions}>
                  <button
                    type="button"
                    className={s.icon}
                    aria-label={r.active ? t('recurring.pause') : t('recurring.resume')}
                    onClick={() => {
                      haptic.selection()
                      setActive.mutate({ id: r.id, active: !r.active }, { onError: (e) => void showAlert(errorText(e)) })
                    }}
                  >
                    {r.active ? <Pause size={18} /> : <Play size={18} />}
                  </button>
                  <button
                    type="button"
                    className={s.icon}
                    aria-label={t('recurring.delete')}
                    onClick={async () => {
                      if (!(await showConfirm(t('recurring.deleteConfirm')))) return
                      haptic.impact('light')
                      remove.mutate(r.id, { onError: (e) => void showAlert(errorText(e)) })
                    }}
                  >
                    <Trash2 size={18} />
                  </button>
                </div>
              )}
            </li>
          )
        })}
      </ul>
    </Section>
  )
}
