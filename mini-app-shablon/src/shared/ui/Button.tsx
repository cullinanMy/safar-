import type { ButtonHTMLAttributes } from 'react'
import { cn } from '@/shared/utils'
import { Spinner } from './Spinner'
import s from './ui.module.css'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger'
  size?: 'medium' | 'large'
  loading?: boolean
  block?: boolean
}

export function Button({
  variant = 'primary',
  size = 'medium',
  loading = false,
  block = false,
  disabled,
  className,
  children,
  ...props
}: ButtonProps) {
  return (
    <button
      className={cn(s.button, s[variant], size === 'large' && s.large, block && s.block, className)}
      disabled={disabled || loading}
      {...props}
    >
      {loading ? <Spinner size={20} /> : children}
    </button>
  )
}

/** Ekran pastiga yopishgan oq panel ichida katta asosiy tugma. Sahifada `withBottomBar` qo'ying. */
export function BottomBar(props: Omit<ButtonProps, 'size' | 'block'>) {
  return (
    <div className={s.bottomBar}>
      <Button size="large" block {...props} />
    </div>
  )
}
