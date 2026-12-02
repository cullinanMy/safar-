import type { ReactNode } from 'react'
import { Bell, type LucideIcon } from 'lucide-react'
import s from './ui.module.css'

export function Banner({ title, children, icon: Icon = Bell }: { title?: ReactNode; children: ReactNode; icon?: LucideIcon }) {
  return (
    <div className={s.banner}>
      <Icon size={22} strokeWidth={1.75} />
      <div>
        {title && <span className={s.bannerTitle}>{title}</span>}
        {children}
      </div>
    </div>
  )
}
