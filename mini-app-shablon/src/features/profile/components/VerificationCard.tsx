import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { BadgeCheck, Camera, Clock, FileCheck2, ImagePlus, ShieldAlert, X } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { openTelegramLink, showAlert } from '@/shared/lib/telegram'
import { Button, Card, Spinner } from '@/shared/ui'
import { cn } from '@/shared/utils'
import { useVerificationActions, useVerificationPhoto, useVerificationQuery } from '../api/profile.queries'
import { compressImage } from '../model/image'
import type { Profile } from '../model/types'
import s from './VerificationCard.module.css'

/**
 * Haydovchi profili: "Tasdiqlangan haydovchi".
 * Hujjat rasmlari shu yerning o'zida yuklanadi (kamera yoki galereya), keyin adminga yuboriladi.
 * Bot orqali yuborish — zaxira yo'l sifatida qoladi.
 */
export function VerificationCard({ profile }: { profile: Profile }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const state = useVerificationQuery(profile.role === 'driver')
  const { upload, remove, submit } = useVerificationActions()
  const input = useRef<HTMLInputElement>(null)
  // har o'zgarishda rasmlar qayta olinadi (o'chirilgandan keyin tartib siljiydi)
  const [version, setVersion] = useState(0)
  const [busy, setBusy] = useState(false)

  if (profile.role !== 'driver' || state.isPending || state.isError) return null
  const v = state.data

  if (v.verified) {
    return (
      <Card className={cn(s.card, s.ok)}>
        <BadgeCheck size={28} className={s.okIcon} />
        <div className={s.body}>
          <span className={s.title}>{t('verify.verifiedTitle')}</span>
          <span className={s.hint}>{t('verify.verifiedHint')}</span>
        </div>
      </Card>
    )
  }

  if (v.status === 'pending') {
    return (
      <Card className={s.card}>
        <Clock size={26} className={s.icon} />
        <div className={s.body}>
          <span className={s.title}>{t('verify.pendingTitle')}</span>
          <span className={s.hint}>{t('verify.pendingHint', { n: v.photos })}</span>
        </div>
      </Card>
    )
  }

  const draft = v.status === 'draft'
  const photos = draft ? v.photos : 0
  const canAdd = photos < v.max_photos

  const pick = async (files: FileList | null) => {
    if (!files?.length) return
    setBusy(true)
    try {
      for (const file of Array.from(files).slice(0, v.max_photos - photos)) {
        const blob = await compressImage(file)
        await upload.mutateAsync(blob)
      }
      haptic.success()
      setVersion((x) => x + 1)
    } catch (e) {
      haptic.error()
      void showAlert(e instanceof Error && e.message === 'not an image' ? t('verify.notImage') : errorText(e))
    } finally {
      setBusy(false)
      if (input.current) input.current.value = ''
    }
  }

  return (
    <Card className={s.wrap}>
      <div className={s.head}>
        {v.status === 'rejected' ? <ShieldAlert size={26} className={s.bad} /> : <FileCheck2 size={26} className={s.icon} />}
        <div className={s.body}>
          <span className={s.title}>{v.status === 'rejected' ? t('verify.rejectedTitle') : t('verify.title')}</span>
          <span className={s.hint}>
            {v.status === 'rejected' && v.reject_reason ? `${t('verify.reason')}: ${v.reject_reason}. ${t('verify.retryHint')}` : t('verify.hintApp')}
          </span>
        </div>
      </div>

      <ol className={s.docs}>
        <li>{t('verify.doc1')}</li>
        <li>{t('verify.doc2')}</li>
        <li>{t('verify.doc3')}</li>
        <li>{t('verify.doc4')}</li>
      </ol>

      <div className={s.grid}>
        {Array.from({ length: photos }, (_, n) => (
          <Thumb
            key={`${version}-${n}`}
            n={n}
            version={version}
            disabled={remove.isPending || busy}
            onRemove={() => {
              haptic.impact('light')
              remove.mutate(n, { onSuccess: () => setVersion((x) => x + 1), onError: (e) => void showAlert(errorText(e)) })
            }}
          />
        ))}
        {canAdd && (
          <button type="button" className={s.add} disabled={busy} onClick={() => input.current?.click()}>
            {busy ? <Spinner size={22} /> : photos === 0 ? <Camera size={26} /> : <ImagePlus size={24} />}
            <span>{busy ? t('verify.uploading') : t('verify.addPhoto')}</span>
          </button>
        )}
      </div>
      {/* capture yo'q — telefon "Kamera yoki Galereya" deb so'raydi */}
      <input ref={input} type="file" accept="image/*" multiple hidden onChange={(e) => void pick(e.target.files)} />

      <Button
        block
        size="large"
        disabled={photos < v.min_photos || busy}
        loading={submit.isPending}
        onClick={() =>
          submit.mutate(undefined, {
            onSuccess: () => haptic.success(),
            onError: (e) => {
              haptic.error()
              void showAlert(errorText(e))
            },
          })
        }
      >
        {photos < v.min_photos ? t('verify.needMore', { n: v.min_photos - photos }) : t('verify.send')}
      </Button>
      <p className={s.private}>{t('verify.private')}</p>
      {v.bot_link && (
        <button type="button" className={s.botLink} onClick={() => openTelegramLink(v.bot_link)}>
          {t('verify.viaBot')}
        </button>
      )}
    </Card>
  )
}

function Thumb({ n, version, disabled, onRemove }: { n: number; version: number; disabled: boolean; onRemove: () => void }) {
  const { t } = useTranslation()
  const photo = useVerificationPhoto(n, version)
  return (
    <div className={s.thumb}>
      {photo.data ? <img src={photo.data} alt={`${n + 1}`} className={s.img} /> : <Spinner size={18} />}
      <button type="button" className={s.remove} aria-label={t('subs.remove')} disabled={disabled} onClick={onRemove}>
        <X size={14} />
      </button>
    </div>
  )
}
