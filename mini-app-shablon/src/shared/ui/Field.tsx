import type { ReactNode, SelectHTMLAttributes, TextareaHTMLAttributes } from 'react'
import { cn } from '@/shared/utils'
import s from './ui.module.css'

interface FieldProps {
  label?: ReactNode
  hint?: ReactNode
  error?: ReactNode
  children: ReactNode
  className?: string
}

/** Forma maydoni o'rami: sarlavha, input, izoh yoki xato. */
export function Field({ label, hint, error, children, className }: FieldProps) {
  return (
    <label className={cn(s.field, className)}>
      {label && <span className={s.label}>{label}</span>}
      {children}
      {error ? <span className={s.error}>{error}</span> : hint && <span className={s.fieldHint}>{hint}</span>}
    </label>
  )
}

export function Select({ className, ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select className={cn(s.input, s.select, className)} {...props} />
}

export function Textarea({ className, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea className={cn(s.input, s.textarea, className)} {...props} />
}
