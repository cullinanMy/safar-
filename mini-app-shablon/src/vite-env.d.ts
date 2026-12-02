/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_URL?: string
  readonly VITE_BOT_USERNAME?: string
  readonly VITE_MOCK_TELEGRAM?: string
  readonly VITE_MOCK_USER_ID?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
