import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { CreditCard } from 'lucide-react'
import { SupportCardView, formatCardNumber } from '@/features/support'
import { ApiError } from '@/shared/api'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert } from '@/shared/lib/telegram'
import { Button, ErrorState, Field, Input, Section, Spinner, Textarea } from '@/shared/ui'
import { useAdminSupport, useSaveSupport } from '../api/admin'
import type { SupportSettings } from '../model/types'
import s from './admin.module.css'

function SupportForm({ initial }: { initial: SupportSettings }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const save = useSaveSupport()
  const [form, setForm] = useState(() => ({ ...initial, card_number: formatCardNumber(initial.card_number) }))
  const set = <K extends keyof SupportSettings>(key: K, value: SupportSettings[K]) => setForm((f) => ({ ...f, [key]: value }))
  const digits = form.card_number.replace(/\D/g, '')
  const cardError = save.error instanceof ApiError && save.error.code === 'invalid_card' ? errorText(save.error) : undefined

  const onSave = () =>
    save.mutate(
      { enabled: form.enabled, card_number: digits, holder: form.holder.trim(), bank: form.bank.trim(), note: form.note.trim() },
      {
        onSuccess: () => {
          haptic.success()
          void showAlert(t('admin.support.saved'))
        },
        onError: (e) => {
          haptic.error()
          if (!(e instanceof ApiError && e.code === 'invalid_card')) void showAlert(errorText(e))
        },
      },
    )

  return (
    <div className={s.stack}>
      <Section icon={CreditCard} title={t('admin.support.title')}>
        <label className={s.switchRow}>
          <span>{t('admin.support.enabled')}</span>
          <input type="checkbox" className={s.switch} checked={form.enabled} onChange={(e) => set('enabled', e.target.checked)} />
        </label>
        <Field label={t('admin.support.card')} error={cardError}>
          <Input
            inputMode="numeric"
            autoComplete="off"
            value={form.card_number}
            onChange={(e) => set('card_number', formatCardNumber(e.target.value.replace(/\D/g, '').slice(0, 16)))}
            placeholder="9860 0000 0000 0000"
          />
        </Field>
        <Field label={t('admin.support.holder')} hint={t('common.optional')}>
          <Input value={form.holder} maxLength={60} onChange={(e) => set('holder', e.target.value)} />
        </Field>
        <Field label={t('admin.support.bank')} hint={t('common.optional')}>
          <Input value={form.bank} maxLength={40} onChange={(e) => set('bank', e.target.value)} />
        </Field>
        <Field label={t('admin.support.note')} hint={t('admin.support.noteHint')}>
          <Textarea rows={3} maxLength={300} value={form.note} onChange={(e) => set('note', e.target.value)} />
        </Field>
        <Button block size="large" disabled={digits.length !== 16} loading={save.isPending} onClick={onSave}>
          {t('common.save')}
        </Button>
      </Section>
      {digits.length === 16 && (
        <>
          <span className={s.previewLabel}>{t('admin.support.preview')}</span>
          <SupportCardView card={{ ...form, card_number: digits, network: save.data?.network ?? initial.network }} />
        </>
      )}
    </div>
  )
}

export function SupportTab() {
  const errorText = useErrorMessage()
  const support = useAdminSupport()
  if (support.isPending) return <Spinner size={24} />
  if (support.isError) return <ErrorState message={errorText(support.error)} onRetry={support.refetch} />
  return <SupportForm initial={support.data} />
}
