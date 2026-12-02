import { create } from 'zustand'
import { persist } from 'zustand/middleware'

/** system = Telegram (yoki OS) mavzusiga ergashadi. */
export type ThemeMode = 'light' | 'dark' | 'system'
export type ResolvedTheme = 'light' | 'dark'

interface ThemeState {
  mode: ThemeMode
  setMode: (mode: ThemeMode) => void
}

export const useThemeStore = create<ThemeState>()(
  persist(
    (set) => ({
      mode: 'system',
      setMode: (mode) => set({ mode }),
    }),
    { name: 'app-theme' },
  ),
)
