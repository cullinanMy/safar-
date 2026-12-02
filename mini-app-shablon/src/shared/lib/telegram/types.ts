/**
 * Telegram WebApp SDK uchun minimal tiplar.
 * To'liq ro'yxat: https://core.telegram.org/bots/webapps
 * Kerak bo'lsa shu yerga qo'shib ket.
 */

export interface TelegramUser {
  id: number
  first_name: string
  last_name?: string
  username?: string
  language_code?: string
  is_premium?: boolean
  photo_url?: string
}

export interface ThemeParams {
  bg_color?: string
  text_color?: string
  hint_color?: string
  link_color?: string
  button_color?: string
  button_text_color?: string
  secondary_bg_color?: string
  header_bg_color?: string
  accent_text_color?: string
  section_bg_color?: string
  destructive_text_color?: string
}

export interface BackButton {
  isVisible: boolean
  show(): BackButton
  hide(): BackButton
  onClick(cb: () => void): BackButton
  offClick(cb: () => void): BackButton
}

export interface MainButtonParams {
  text?: string
  color?: string
  text_color?: string
  is_active?: boolean
  is_visible?: boolean
}

export interface MainButton {
  text: string
  isVisible: boolean
  isActive: boolean
  isProgressVisible: boolean
  setText(text: string): MainButton
  onClick(cb: () => void): MainButton
  offClick(cb: () => void): MainButton
  show(): MainButton
  hide(): MainButton
  enable(): MainButton
  disable(): MainButton
  showProgress(leaveActive?: boolean): MainButton
  hideProgress(): MainButton
  setParams(params: MainButtonParams): MainButton
}

export interface HapticFeedback {
  impactOccurred(style: 'light' | 'medium' | 'heavy' | 'rigid' | 'soft'): HapticFeedback
  notificationOccurred(type: 'error' | 'success' | 'warning'): HapticFeedback
  selectionChanged(): HapticFeedback
}

export interface CloudStorage {
  setItem(key: string, value: string, cb?: (err: string | null, ok?: boolean) => void): CloudStorage
  getItem(key: string, cb: (err: string | null, value?: string) => void): CloudStorage
  removeItem(key: string, cb?: (err: string | null, ok?: boolean) => void): CloudStorage
}

export interface RequestContactResult {
  status: 'sent' | 'cancelled'
  responseUnsafe?: {
    contact?: { phone_number: string; first_name?: string; user_id?: number }
  }
}

export type TelegramEvent =
  | 'themeChanged'
  | 'viewportChanged'
  | 'mainButtonClicked'
  | 'backButtonClicked'
  | 'activated'
  | 'deactivated'

/** Bot API 8.0+: GPS Telegram orqali (brauzer ruxsatisiz). */
export interface TelegramLocationManager {
  isInited: boolean
  isLocationAvailable: boolean
  isAccessRequested: boolean
  isAccessGranted: boolean
  init(callback?: () => void): void
  getLocation(callback: (data: { latitude: number; longitude: number } | null) => void): void
  openSettings(): void
}

export interface TelegramWebApp {
  LocationManager?: TelegramLocationManager
  initData: string
  initDataUnsafe: {
    user?: TelegramUser
    start_param?: string
    auth_date?: number
    hash?: string
    query_id?: string
  }
  version: string
  platform: string
  colorScheme: 'light' | 'dark'
  themeParams: ThemeParams
  isExpanded: boolean
  viewportHeight: number
  viewportStableHeight: number
  BackButton: BackButton
  MainButton: MainButton
  HapticFeedback: HapticFeedback
  CloudStorage: CloudStorage
  ready(): void
  expand(): void
  close(): void
  isVersionAtLeast(version: string): boolean
  setHeaderColor(color: string): void
  setBackgroundColor(color: string): void
  enableClosingConfirmation(): void
  disableClosingConfirmation(): void
  disableVerticalSwipes?(): void
  showAlert(message: string, cb?: () => void): void
  showConfirm(message: string, cb?: (ok: boolean) => void): void
  openLink(url: string, options?: { try_instant_view?: boolean }): void
  openTelegramLink(url: string): void
  /** Bot API 6.9+ */
  requestContact?(cb?: (shared: boolean, result: RequestContactResult) => void): void
  onEvent(event: TelegramEvent, cb: () => void): void
  offEvent(event: TelegramEvent, cb: () => void): void
}

declare global {
  interface Window {
    Telegram?: { WebApp: TelegramWebApp }
  }
}
