/// <reference types="vite/client" />
import 'vue'

declare global {

interface TelegramWebAppUser {
  id: number
  first_name: string
  last_name?: string
  username?: string
  language_code?: string
  photo_url?: string
}

interface TelegramWebView {
  initParams?: Record<string, string | undefined>
}

interface TelegramWebviewProxy {
  postEvent?: (eventType: string, eventData?: string) => void
}

interface TelegramDeviceStorage {
  setItem(key: string, value: string, callback?: (error: string | null, stored?: boolean) => void): TelegramDeviceStorage
  getItem(key: string, callback: (error: string | null, value?: string | null) => void): TelegramDeviceStorage
  removeItem(key: string, callback?: (error: string | null, removed?: boolean) => void): TelegramDeviceStorage
}

interface TelegramSecureStorage {
  setItem(key: string, value: string, callback?: (error: string | null, stored?: boolean) => void): TelegramSecureStorage
  getItem(key: string, callback: (error: string | null, value?: string | null) => void): TelegramSecureStorage
  removeItem(key: string, callback?: (error: string | null, removed?: boolean) => void): TelegramSecureStorage
}

interface TelegramDeviceOrientation {
  isStarted?: boolean
  absolute?: boolean
  alpha?: number
  beta?: number
  gamma?: number
  start(params?: { refresh_rate?: number; need_absolute?: boolean }, callback?: (started: boolean) => void): TelegramDeviceOrientation
  stop(callback?: (stopped: boolean) => void): TelegramDeviceOrientation
}

interface TelegramWebApp {
  version?: string
  platform?: string
  initData: string
  initDataUnsafe: { user?: TelegramWebAppUser; start_param?: string }
  colorScheme: 'light' | 'dark'
  themeParams?: Record<string, string | undefined>
  safeAreaInset?: TelegramInsets
  contentSafeAreaInset?: TelegramInsets
  viewportHeight?: number
  viewportStableHeight?: number
  isActive?: boolean
  isFullscreen?: boolean
  ready(): void
  expand(): void
  close(): void
  openLink(url: string, options?: { try_instant_view?: boolean }): void
  openTelegramLink(url: string): void
  openInvoice(url: string, callback?: (status: string) => void): void
  setHeaderColor?(color: string): void
  setBackgroundColor?(color: string): void
  setBottomBarColor?(color: string): void
  isVersionAtLeast?(version: string): boolean
  requestFullscreen?(): void
  exitFullscreen?(): void
  lockOrientation?(): void
  unlockOrientation?(): void
  addToHomeScreen?(): void
  checkHomeScreenStatus?(callback?: (status: 'unsupported' | 'unknown' | 'added' | 'missed') => void): void
  hideKeyboard?(): void
  downloadFile?(params: { url: string; file_name: string }, callback?: (accepted: boolean) => void): void
  shareMessage?(msgId: string, callback?: (sent: boolean) => void): void
  enableClosingConfirmation?(): void
  disableClosingConfirmation?(): void
  disableVerticalSwipes?(): void
  enableVerticalSwipes?(): void
  onEvent?(eventType: string, callback: (...args: unknown[]) => void): void
  offEvent?(eventType: string, callback: (...args: unknown[]) => void): void
  DeviceStorage?: TelegramDeviceStorage
  SecureStorage?: TelegramSecureStorage
  DeviceOrientation?: TelegramDeviceOrientation
  BackButton?: {
    isVisible: boolean
    show(): void
    hide(): void
    onClick(callback: () => void): void
    offClick(callback: () => void): void
  }
  MainButton?: TelegramMainButton
  SecondaryButton?: TelegramMainButton
  SettingsButton?: {
    show(): void
    hide(): void
    onClick(callback: () => void): void
    offClick(callback: () => void): void
  }
  HapticFeedback?: {
    impactOccurred(style: 'light' | 'medium' | 'heavy' | 'rigid' | 'soft'): void
    notificationOccurred(type: 'error' | 'success' | 'warning'): void
    selectionChanged?(): void
  }
}

interface TelegramMainButton {
  show(): void
  hide(): void
  enable(): void
  disable(): void
  setText(text: string): void
  showProgress(leaveActive?: boolean): void
  hideProgress(): void
  onClick(callback: () => void): void
  offClick(callback: () => void): void
}

interface TelegramInsets {
  top: number
  right: number
  bottom: number
  left: number
}

interface Window {
  Telegram?: { WebApp?: TelegramWebApp; WebView?: TelegramWebView }
  TelegramWebviewProxy?: TelegramWebviewProxy
  TelegramWebviewProxyProto?: TelegramWebviewProxy
}
}

declare module 'vue' {
  interface ComponentCustomProperties {
    $t: (key: string, variables?: Record<string, string | number>) => string
  }
}
