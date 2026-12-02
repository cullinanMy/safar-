import { useHaptic, useLanguage } from '@/shared/hooks'
import { LANGUAGE_LABELS, SUPPORTED_LANGUAGES, type Language } from '@/shared/i18n'
import { SegmentedControl } from '@/shared/ui'

export function LanguageSwitcher() {
  const { language, setLanguage } = useLanguage()
  const haptic = useHaptic()

  return (
    <SegmentedControl<Language>
      value={language}
      options={SUPPORTED_LANGUAGES.map((lang) => ({ value: lang, label: LANGUAGE_LABELS[lang] }))}
      onChange={(value) => {
        haptic.selection()
        setLanguage(value)
      }}
    />
  )
}
