import { useEffect, useRef, useState } from 'react'
import { Check, ChevronDown, Globe } from 'lucide-react'
import { useHaptic, useLanguage } from '@/shared/hooks'
import { LANGUAGE_LABELS, LANGUAGE_SHORT, SUPPORTED_LANGUAGES } from '@/shared/i18n'
import { cn } from '@/shared/utils'
import s from './LanguageSwitch.module.css'

/**
 * Ixcham til tanlagich: yopiq holatda faqat joriy til (🌐 UZ ▾),
 * bosilsa ro'yxat ochiladi — UZ · ЎЗ · RU · EN (ЎЗ — o'zbek kirill).
 * Tashqariga bosilsa yoki til tanlansa yopiladi.
 */
export function LanguageSwitch({ onDark = false }: { onDark?: boolean }) {
  const { language, setLanguage } = useLanguage()
  const haptic = useHaptic()
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const close = (e: PointerEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false)
    }
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    document.addEventListener('pointerdown', close)
    document.addEventListener('keydown', esc)
    return () => {
      document.removeEventListener('pointerdown', close)
      document.removeEventListener('keydown', esc)
    }
  }, [open])

  return (
    <div ref={root} className={cn(s.root, onDark && s.onDark)}>
      <button
        type="button"
        className={cn(s.toggle, open && s.toggleOpen)}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label="Language"
        onClick={() => {
          haptic.selection()
          setOpen((o) => !o)
        }}
      >
        <Globe size={16} strokeWidth={2} />
        <span>{LANGUAGE_SHORT[language]}</span>
        <ChevronDown size={14} strokeWidth={2.4} className={cn(s.chevron, open && s.chevronOpen)} />
      </button>
      {open && (
        <ul className={s.menu} role="listbox" aria-label="Language">
          {SUPPORTED_LANGUAGES.map((lang) => (
            <li key={lang}>
              <button
                type="button"
                role="option"
                aria-selected={language === lang}
                className={cn(s.option, language === lang && s.optionActive)}
                onClick={() => {
                  setOpen(false)
                  if (lang === language) return
                  haptic.selection()
                  setLanguage(lang)
                }}
              >
                <span className={s.short}>{LANGUAGE_SHORT[lang]}</span>
                <span className={s.label}>{LANGUAGE_LABELS[lang]}</span>
                {language === lang && <Check size={16} strokeWidth={2.4} className={s.check} />}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
