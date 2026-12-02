import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Camera, Trash2, UserRound } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert, showConfirm } from '@/shared/lib/telegram'
import { Avatar, Spinner } from '@/shared/ui'
import { useMyPhotos, usePhotoActions } from '../api/profile.queries'
import { compressImage } from '../model/image'
import type { Profile } from '../model/types'
import s from './AvatarPicker.module.css'

/** Katta profil rasmi — ism qatorida turadi. Bosilsa rasm tanlanadi; bor bo'lsa pastida "Öçiriş". */
export function AvatarPicker({ profile }: { profile: Profile }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const photos = useMyPhotos()
  const { upload, remove } = usePhotoActions()
  const input = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)

  const avatarId = photos.data?.items.find((p) => p.kind === 'avatar' && profile.avatar_url.includes(p.id))?.id

  const send = async (files: FileList | null, el: HTMLInputElement) => {
    if (!files?.length) return
    setBusy(true)
    try {
      await upload.mutateAsync({ kind: 'avatar', file: await compressImage(files[0]) })
      haptic.success()
    } catch (e) {
      haptic.error()
      void showAlert(e instanceof Error && e.message === 'not an image' ? t('verify.notImage') : errorText(e))
    } finally {
      setBusy(false)
      el.value = ''
    }
  }

  const drop = async () => {
    if (!avatarId || !(await showConfirm(t('photos.deleteConfirm')))) return
    haptic.impact('light')
    remove.mutate(avatarId, { onError: (e) => void showAlert(errorText(e)) })
  }

  return (
    <div className={s.wrap}>
      <button
        type="button"
        className={s.btn}
        aria-label={profile.avatar_url ? t('photos.change') : t('photos.add')}
        disabled={busy}
        onClick={() => input.current?.click()}
      >
        {busy ? <Spinner size={26} /> : <Avatar src={profile.avatar_url} icon={UserRound} size={96} />}
        <span className={s.badge}>
          <Camera size={15} />
        </span>
      </button>
      {avatarId && !busy && (
        <button type="button" className={s.remove} onClick={() => void drop()}>
          <Trash2 size={13} /> {t('photos.delete')}
        </button>
      )}
      <input ref={input} type="file" accept="image/*" hidden onChange={(e) => void send(e.target.files, e.target)} />
    </div>
  )
}
