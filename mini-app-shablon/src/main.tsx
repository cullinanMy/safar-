import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { initTelegram } from '@/shared/lib/telegram'
import '@/shared/i18n'
import '@/app/styles/global.css'
import { App } from '@/app/App'

initTelegram()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
