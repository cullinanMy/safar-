import { Suspense } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useClaimReferral } from '@/features/referral'
import { useBackButton, useOnlineStatus, usePhoneLinks } from '@/shared/hooks'
import { PageLoader } from '@/shared/ui'
import { paths } from '@/shared/config'
import s from './RootLayout.module.css'

/**
 * Navigatsiya bosh sahifadagi menyu kartalari orqali (pastki tab yo'q).
 * Bosh sahifadan boshqa hamma joyda Telegram "Orqaga" tugmasi ko'rinadi.
 */
export function RootLayout() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const online = useOnlineStatus()
  // Do'st havolasi orqali kelgan yangi foydalanuvchini taklif qilganga bog'laymiz
  useClaimReferral(true)
  usePhoneLinks()

  useBackButton(() => {
    if (window.history.length > 1) navigate(-1)
    else navigate(paths.home, { replace: true })
  }, pathname !== paths.home)

  return (
    <div className={s.layout}>
      {!online && <div className={s.offline}>{t('common.offline')}</div>}
      <main className={s.main}>
        <Suspense fallback={<PageLoader />}>
          <Outlet />
        </Suspense>
      </main>
    </div>
  )
}
