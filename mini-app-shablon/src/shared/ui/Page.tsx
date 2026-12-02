import type { ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { ChevronLeft } from 'lucide-react'
import { isTelegram } from '@/shared/lib/telegram'
import { cn } from '@/shared/utils'
import s from './ui.module.css'

interface PageProps {
  /** Header sarlavhasi. Bo'lmasa header ko'rsatilmaydi. */
  title?: ReactNode
  /** Header'da orqaga tugmasi (Telegram ichida native BackButton ishlaydi). */
  back?: boolean
  /** Pastda BottomBar bo'lsa kontent ostida joy qoldiradi */
  withBottomBar?: boolean
  /** Header'ning o'ng tomoni (masalan, til tanlagich) */
  headerRight?: ReactNode
  children: ReactNode
}

/** Har bir sahifaning tashqi o'rami: oq header + kulrang fonda kartalar. */
export function Page({ title, back = true, withBottomBar = false, headerRight, children }: PageProps) {
  const navigate = useNavigate()
  return (
    <>
      {title && (
        <header className={s.header}>
          {back && !isTelegram ? (
            <button type="button" className={s.headerBack} onClick={() => navigate(-1)} aria-label="back">
              <ChevronLeft size={26} />
            </button>
          ) : (
            <span />
          )}
          <h1 className={s.headerTitle}>{title}</h1>
          {headerRight ? <span className={s.headerRight}>{headerRight}</span> : <span />}
        </header>
      )}
      <section className={cn(s.page, withBottomBar && s.withBar)}>{children}</section>
    </>
  )
}
