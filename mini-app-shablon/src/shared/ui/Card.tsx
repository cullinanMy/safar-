import type { HTMLAttributes, ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'
import { cn } from '@/shared/utils'
import s from './ui.module.css'

export function Card({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn(s.card, className)} {...props} />
}

interface SectionProps {
  icon?: LucideIcon
  title?: ReactNode
  /** Sarlavha qatorining o'ng tomoni (masalan, switch) */
  aside?: ReactNode
  children?: ReactNode
  className?: string
  id?: string
}

/** Ikonali sarlavha + kontentli oq karta (forma bo'limlari). */
export function Section({ icon: Icon, title, aside, children, className, id }: SectionProps) {
  return (
    <Card className={cn(s.section, className)} id={id}>
      {(title || Icon) && (
        <div className={s.sectionHead}>
          {Icon && <Icon size={22} strokeWidth={1.75} />}
          <span style={{ flex: 1 }}>{title}</span>
          {aside}
        </div>
      )}
      {children}
    </Card>
  )
}

/** Profil rasmi: bo'lmasa ikonka (IconCircle). */
export function Avatar({ src, icon, size = 48, accent = false, alt = '' }: { src?: string; icon: LucideIcon; size?: number; accent?: boolean; alt?: string }) {
  if (!src) return <IconCircle icon={icon} size={size} accent={accent} />
  return <img src={src} alt={alt} className={s.avatar} style={{ width: size, height: size }} loading="lazy" decoding="async" />
}

export function IconCircle({ icon: Icon, size = 48, accent = false }: { icon: LucideIcon; size?: number; accent?: boolean }) {
  return (
    <span className={cn(s.iconCircle, accent && s.iconAccent)} style={{ width: size, height: size }}>
      <Icon size={Math.round(size * 0.46)} strokeWidth={1.75} />
    </span>
  )
}
