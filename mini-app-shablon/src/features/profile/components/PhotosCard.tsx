import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Car, ImagePlus, Trash2 } from 'lucide-react'
import { useErrorMessage, useHaptic } from '@/shared/hooks'
import { showAlert, showConfirm } from '@/shared/lib/telegram'
import { Section, Spinner } from '@/shared/ui'
import { useMyPhotos, usePhotoActions } from '../api/profile.queries'
import { compressImage } from '../model/image'
import type { Profile } from '../model/types'
import s from './PhotosCard.module.css'

/** Mashina rasmlari (faqat haydovchi, 3 tagacha). E'lonlarda va ochiq sahifada ko'rinadi. Profil rasmi — `<AvatarPicker />`. */
export function PhotosCard({ profile }: { profile: Profile }) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const errorText = useErrorMessage()
  const photos = useMyPhotos()
  const { upload, remove } = usePhotoActions()
  const carInput = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)

  const cars = photos.data?.items.filter((p) => p.kind === 'car') ?? []
  const maxCar = photos.data?.max_car ?? 3

  const send = async (files: FileList | null, input: HTMLInputElement | null) => {
    if (!files?.length) return
    setBusy(true)
    try {
      for (const file of Array.from(files).slice(0, maxCar - cars.length)) {
        const blob = await compressImage(file)
        await upload.mutateAsync({ kind: 'car', file: blob })
      }
      haptic.success()
    } catch (e) {
      haptic.error()
      void showAlert(e instanceof Error && e.message === 'not an image' ? t('verify.notImage') : errorText(e))
    } finally {
      setBusy(false)
      if (input) input.value = ''
    }
  }

  const drop = async (id: string) => {
    if (!(await showConfirm(t('photos.deleteConfirm')))) return
    haptic.impact('light')
    remove.mutate(id, { onError: (e) => void showAlert(errorText(e)) })
  }

  if (profile.role !== 'driver') return null

  return (
    <Section icon={Car} title={t('photos.car', { n: cars.length, max: maxCar })}>
      <p className={s.lead}>{t('photos.leadDriver')}</p>
      <div className={s.grid}>
        {cars.map((p) => (
          <div key={p.id} className={s.thumb}>
            <img src={p.url} alt="" loading="lazy" />
            <button type="button" className={s.remove} aria-label={t('photos.delete')} onClick={() => void drop(p.id)}>
              <Trash2 size={16} />
            </button>
          </div>
        ))}
        {cars.length < maxCar && (
          <button type="button" className={s.add} onClick={() => carInput.current?.click()} disabled={busy}>
            {busy ? <Spinner size={22} /> : <ImagePlus size={26} strokeWidth={1.6} />}
          </button>
        )}
      </div>
      <input ref={carInput} type="file" accept="image/*" multiple hidden onChange={(e) => void send(e.target.files, e.target)} />
    </Section>
  )
}
