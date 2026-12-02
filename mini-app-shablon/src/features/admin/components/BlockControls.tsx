import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert, showConfirm } from '@/shared/lib/telegram'
import { Button, Chip, ChipRow, Sheet, Textarea } from '@/shared/ui'
import { usePurgePhotos, useSetBlocked } from '../api/admin'
import type { AdminUser } from '../model/types'
import { cn } from '@/shared/utils'
import s from './admin.module.css'

const REASONS = ['fake', 'spam', 'rude', 'phone'] as const

/** Bloklash / blokdan chiqarish / rasmlarini o'chirish — ro'yxatda ham, foydalanuvchi sahifasida ham. */
export function BlockControls({ user }: { user: AdminUser }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const setBlocked = useSetBlocked()
  const purge = usePurgePhotos()
  const [asking, setAsking] = useState(false)
  const [reason, setReason] = useState('')
  const name = [user.first_name, user.last_name].filter(Boolean).join(' ') || `ID ${user.telegram_id}`
  if (user.is_admin) return null

  const apply = (blocked: boolean, why = '') =>
    setBlocked.mutate(
      { id: user.id, blocked, reason: why.trim() },
      {
        onSuccess: () => {
          haptic.success()
          setAsking(false)
          setReason('')
        },
        onError: (e) => void showAlert(errorText(e)),
      },
    )

  return (
    <>
      <div className={cn(s.actions, s.actionsWrap)}>
        {(user.avatar_url || user.role === 'driver') && (
          <Button
            variant="secondary"
            loading={purge.isPending}
            onClick={async () => {
              if (!(await showConfirm(t('admin.users.purgeConfirm', { name })))) return
              purge.mutate(user.id, {
                onSuccess: (r) => {
                  haptic.success()
                  void showAlert(t('admin.users.purged', { n: r.removed }))
                },
                onError: (e) => void showAlert(errorText(e)),
              })
            }}
          >
            {t('admin.users.purgePhotos')}
          </Button>
        )}
        {user.blocked ? (
          <Button variant="secondary" loading={setBlocked.isPending} onClick={() => apply(false)}>
            {t('admin.users.unblock')}
          </Button>
        ) : (
          <Button variant="danger" onClick={() => setAsking(true)}>
            {t('admin.users.block')}
          </Button>
        )}
      </div>
      <Sheet
        open={asking}
        onClose={() => setAsking(false)}
        title={t('admin.users.blockTitle', { name })}
        footer={
          <>
            <Button variant="secondary" onClick={() => setAsking(false)}>
              {t('common.cancel')}
            </Button>
            <Button variant="danger" loading={setBlocked.isPending} onClick={() => apply(true, reason)}>
              {t('admin.users.block')}
            </Button>
          </>
        }
      >
        <p className={s.total}>{t('admin.users.blockHint')}</p>
        <ChipRow wrap>
          {REASONS.map((r) => {
            const text = t(`admin.users.reasons.${r}`)
            return (
              <Chip key={r} active={reason === text} onClick={() => setReason(text)}>
                {text}
              </Chip>
            )
          })}
        </ChipRow>
        <Textarea rows={3} maxLength={300} placeholder={t('admin.users.reasonPlaceholder')} value={reason} onChange={(e) => setReason(e.target.value)} />
      </Sheet>
    </>
  )
}
