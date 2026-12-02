import { useThemeStore, type ResolvedTheme } from '@/shared/store'
import { useTelegramColorScheme } from './useTelegramColorScheme'

/** Joriy rejim (light/dark/system) va amalda qo'llangan mavzu. */
export function useTheme() {
  const mode = useThemeStore((s) => s.mode)
  const setMode = useThemeStore((s) => s.setMode)
  const systemTheme = useTelegramColorScheme()
  const theme: ResolvedTheme = mode === 'system' ? systemTheme : mode
  return { mode, setMode, theme, isDark: theme === 'dark' }
}
