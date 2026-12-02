import { useTranslation } from 'react-i18next'
import { useHaptic, useTheme } from '@/shared/hooks'
import type { ThemeMode } from '@/shared/store'
import { SegmentedControl } from '@/shared/ui'

const OPTIONS = [
  { value: 'light', label: 'settings.themeLight' },
  { value: 'dark', label: 'settings.themeDark' },
  { value: 'system', label: 'settings.themeSystem' },
] as const

export function ThemeSwitcher() {
  const { t } = useTranslation()
  const { mode, setMode } = useTheme()
  const haptic = useHaptic()

  return (
    <SegmentedControl<ThemeMode>
      value={mode}
      options={OPTIONS.map((o) => ({ value: o.value, label: t(o.label) }))}
      onChange={(value) => {
        haptic.selection()
        setMode(value)
      }}
    />
  )
}
