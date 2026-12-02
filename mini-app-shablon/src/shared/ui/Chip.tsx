import type { ReactNode } from 'react'
import { cn } from '@/shared/utils'
import s from './ui.module.css'

interface ChipProps {
  active?: boolean
  onClick?: () => void
  children: ReactNode
  className?: string
}

export function Chip({ active = false, onClick, children, className }: ChipProps) {
  return (
    <button type="button" aria-pressed={active} className={cn(s.chip, active && s.chipActive, className)} onClick={onClick}>
      {children}
    </button>
  )
}

/** Gorizontal aylantiriladigan (yoki `wrap` bilan qatorlarga bo'linadigan) chiplar qatori. */
export function ChipRow({ children, wrap = false }: { children: ReactNode; wrap?: boolean }) {
  return <div className={cn(s.chips, wrap && s.chipsWrap)}>{children}</div>
}

