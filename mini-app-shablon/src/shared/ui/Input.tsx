import type { InputHTMLAttributes } from 'react'
import { cn } from '@/shared/utils'
import s from './ui.module.css'

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={cn(s.input, className)} {...props} />
}
