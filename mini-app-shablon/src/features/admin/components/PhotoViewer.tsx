import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useTranslation } from 'react-i18next'
import { ChevronLeft, ChevronRight, X, ZoomIn, ZoomOut } from 'lucide-react'
import { useHaptic } from '@/shared/hooks'
import { Spinner } from '@/shared/ui'
import { useVerificationPhoto } from '../api/admin'
import s from './PhotoViewer.module.css'

const ZOOM = 2.5

interface Props {
  id: string
  count: number
  index: number
  onIndex: (n: number) => void
  onClose: () => void
}

/**
 * Hujjat rasmlarini to'liq ekranda ko'rish: chap/o'ng (yoki surish) bilan almashtirish, ikki marta bosish yoki
 * «+» bilan kattalashtirish; kattalashganda barmoq bilan suriladi. Rasmlar `useVerificationPhoto` keshidan
 * olinadi (qayta yuklanmaydi), tashqariga hech qayerga chiqmaydi.
 */
export function PhotoViewer({ id, count, index, onIndex, onClose }: Props) {
  const { t } = useTranslation()
  const haptic = useHaptic()
  const photo = useVerificationPhoto(id, index, true)
  const [zoomed, setZoomed] = useState(false)
  const box = useRef<HTMLDivElement>(null)
  const touch = useRef<{ x: number; y: number } | null>(null)
  const lastTap = useRef(0)

  const go = (n: number) => {
    if (n < 0 || n >= count) return
    haptic.selection()
    setZoomed(false)
    onIndex(n)
  }

  const toggleZoom = (clientX?: number, clientY?: number) => {
    const el = box.current
    const next = !zoomed
    setZoomed(next)
    // bosilgan joy markazda qolsin
    if (next && el && clientX !== undefined && clientY !== undefined) {
      const r = el.getBoundingClientRect()
      const fx = (clientX - r.left) / r.width
      const fy = (clientY - r.top) / r.height
      requestAnimationFrame(() => {
        el.scrollLeft = fx * el.scrollWidth - r.width / 2
        el.scrollTop = fy * el.scrollHeight - r.height / 2
      })
    }
  }

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
      if (e.key === 'ArrowLeft') go(index - 1)
      if (e.key === 'ArrowRight') go(index + 1)
    }
    window.addEventListener('keydown', onKey)
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      window.removeEventListener('keydown', onKey)
      document.body.style.overflow = prev
    }
  })

  return createPortal(
    <div className={s.overlay} role="dialog" aria-modal="true">
      <div className={s.top}>
        <span className={s.counter}>
          {index + 1} / {count}
        </span>
        <button type="button" className={s.icon} aria-label={zoomed ? t('admin.verify.zoomOut') : t('admin.verify.zoomIn')} onClick={() => toggleZoom()}>
          {zoomed ? <ZoomOut size={22} /> : <ZoomIn size={22} />}
        </button>
        <button type="button" className={s.icon} aria-label={t('admin.listings.close')} onClick={onClose}>
          <X size={24} />
        </button>
      </div>

      <div
        ref={box}
        className={zoomed ? s.stageZoomed : s.stage}
        onClick={(e) => {
          // ikki marta tez bosish — kattalashtirish/kichraytirish
          const now = Date.now()
          if (now - lastTap.current < 300) toggleZoom(e.clientX, e.clientY)
          lastTap.current = now
        }}
        onTouchStart={(e) => {
          if (zoomed || e.touches.length !== 1) return
          touch.current = { x: e.touches[0].clientX, y: e.touches[0].clientY }
        }}
        onTouchEnd={(e) => {
          const start = touch.current
          touch.current = null
          if (zoomed || !start) return
          const dx = e.changedTouches[0].clientX - start.x
          const dy = e.changedTouches[0].clientY - start.y
          if (Math.abs(dx) > 50 && Math.abs(dx) > Math.abs(dy) * 1.5) go(dx < 0 ? index + 1 : index - 1)
        }}
      >
        {photo.isPending ? (
          <Spinner size={28} />
        ) : photo.isError ? (
          <span className={s.error}>{t('common.error')}</span>
        ) : (
          <img src={photo.data} alt={`${index + 1}`} className={s.img} style={zoomed ? { width: `${ZOOM * 100}%` } : undefined} draggable={false} />
        )}
      </div>

      {count > 1 && (
        <>
          <button type="button" className={`${s.nav} ${s.prev}`} aria-label="‹" disabled={index === 0} onClick={() => go(index - 1)}>
            <ChevronLeft size={28} />
          </button>
          <button type="button" className={`${s.nav} ${s.next}`} aria-label="›" disabled={index === count - 1} onClick={() => go(index + 1)}>
            <ChevronRight size={28} />
          </button>
        </>
      )}
      <p className={s.hint}>{t('admin.verify.viewerHint')}</p>
    </div>,
    document.body,
  )
}
