import { type ReactNode, useEffect } from 'react'
import { createPortal } from 'react-dom'
import { Star, X } from 'lucide-react'
import { useHaptic } from '@/shared/hooks'
import { cn } from '@/shared/utils'
import s from './Sheet.module.css'

interface SheetProps {
  open: boolean
  onClose: () => void
  title?: ReactNode
  children: ReactNode
  /** Pastdagi tugmalar */
  footer?: ReactNode
}

/** Pastdan chiqadigan oyna (kalendar, "Topdim", baho, bloklash sababi). */
export function Sheet({ open, onClose, title, children, footer }: SheetProps) {
  useEffect(() => {
    if (!open) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose()
    const overflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    window.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = overflow
      window.removeEventListener('keydown', onKey)
    }
  }, [open, onClose])

  if (!open) return null
  return createPortal(
    <div className={s.overlay} onClick={onClose} role="presentation">
      <div className={s.panel} role="dialog" aria-modal="true" onClick={(e) => e.stopPropagation()}>
        <span className={s.grip} />
        <div className={s.head}>
          <span className={s.title}>{title}</span>
          <button type="button" className={s.close} onClick={onClose} aria-label="×">
            <X size={20} />
          </button>
        </div>
        <div className={s.body}>{children}</div>
        {footer && <div className={s.footer}>{footer}</div>}
      </div>
    </div>,
    document.body,
  )
}

/** 1–5 yulduz. */
export function Stars({ value, onChange, size = 40 }: { value: number; onChange?: (v: number) => void; size?: number }) {
  const haptic = useHaptic()
  return (
    <div className={s.stars} role="radiogroup">
      {[1, 2, 3, 4, 5].map((n) => (
        <button
          key={n}
          type="button"
          role="radio"
          aria-checked={value === n}
          aria-label={`${n}`}
          className={cn(s.star, n <= value && s.starOn)}
          disabled={!onChange}
          onClick={() => {
            haptic.selection()
            onChange?.(n)
          }}
        >
          <Star size={size} fill="currentColor" strokeWidth={1.5} />
        </button>
      ))}
    </div>
  )
}
